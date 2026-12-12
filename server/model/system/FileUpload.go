package system

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"
	"strings"
	"time"

	"gorm.io/gorm"
)

// FileInfo 图片信息对象
type FileInfo struct {
	gorm.Model
	Link        string `json:"link" gorm:"type:text"`                        // 图片链接
	Uid         int    `json:"uid"`                                          // 上传人ID
	RelevanceId int64  `json:"relevanceId,string" gorm:"index:idx_file_rid"` // 关联资源ID
	Type        int    `json:"type"`                                         // 文件类型 (0 影片封面, 1 用户头像)
	Fid         string `json:"fid"`                                          // 图片唯一标识, 通常为文件名
	FileType    string `json:"fileType"`                                     // 文件类型, txt, png, jpg
}

// VirtualPicture 采集入站,待同步的图片信息
type VirtualPicture struct {
	Id   int64  `json:"id,string"` // 关联影片ID
	Link string `json:"link"`      // 图片链接
}

// PictureQueue 待同步图片队列
type PictureQueue struct {
	Id        int64  `gorm:"primaryKey" json:"id"`
	Mid       int64  `json:"mid,string"`            // 关联影片ID
	Link      string `json:"link" gorm:"type:text"` // 图片链接
	CreatedAt int64  `json:"createdAt"`             // 入队时间戳
}

// TableName 设置待同步图片队列表名
func (pq *PictureQueue) TableName() string {
	return config.PictureQueueTableName
}

//------------------------------------------------本地图库------------------------------------------------

// TableName 设置图片存储表的表名
func (f *FileInfo) TableName() string {
	return config.FileTableName
}

// StoragePath 获取文件的保存路径
func (f *FileInfo) StoragePath() string {
	var storage string
	switch f.FileType {
	case "jpeg", "jpg", "png", "webp":
		storage = strings.Replace(f.Link, config.FilmPictureAccess, fmt.Sprint(config.FilmPictureUploadDir, "/"), 1)
	default:
	}
	return storage
}

// CreateFileTable 创建图片关联信息存储表
func CreateFileTable() {
	if !ExistFileTable() {
		if err := db.Mdb.AutoMigrate(&FileInfo{}); err != nil {
			log.Println("Create Table FileInfo Failed: ", err)
		}
	}
}

// ExistFileTable 是否存在Picture表
func ExistFileTable() bool {
	return db.Mdb.Migrator().HasTable(&FileInfo{})
}

// SaveGallery 保存图片关联信息
func SaveGallery(f FileInfo) {
	if err := db.Mdb.Create(&f).Error; err != nil {
		log.Println("Save Gallery Failed: ", err)
	}
}

// ExistFileInfoByRid 查找图片信息是否存在
func ExistFileInfoByRid(rid int64) bool {
	var count int64
	db.Mdb.Model(&FileInfo{}).Where("relevance_id = ?", rid).Count(&count)
	return count > 0
}

// GetFileInfoByRid 通过关联的资源id获取对应的图片信息
func GetFileInfoByRid(rid int64) FileInfo {
	var f FileInfo
	db.Mdb.Where("relevance_id = ?", rid).First(&f)
	return f
}

// GetFileInfoById 通过ID获取对应的图片信息
func GetFileInfoById(id uint) FileInfo {
	var f = FileInfo{}
	db.Mdb.First(&f, id)
	return f
}

// GetFileInfoPage 获取文件关联信息分页数据
func GetFileInfoPage(tl []string, page *Page) []FileInfo {
	var fl []FileInfo
	query := db.Mdb.Model(&FileInfo{}).Where("file_type IN ?", tl).Order("id DESC")
	// 获取分页相关参数
	GetPage(query, page)
	// 获取分页数据
	if err := query.Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Find(&fl).Error; err != nil {
		log.Println(err)
		return nil
	}
	return fl
}

func DelFileInfo(id uint) {
	db.Mdb.Unscoped().Delete(&FileInfo{}, id)
}

//------------------------------------------------图片同步------------------------------------------------

// CreatePictureQueueTable 创建待同步图片队列表
func CreatePictureQueueTable() {
	if !db.Mdb.Migrator().HasTable(&PictureQueue{}) {
		if err := db.Mdb.AutoMigrate(&PictureQueue{}); err != nil {
			log.Println("Create Table PictureQueue Failed: ", err)
		}
	}
}

// SaveVirtualPic 保存待同步的图片信息
func SaveVirtualPic(pl []VirtualPicture) error {
	if len(pl) <= 0 {
		return nil
	}
	var ql []PictureQueue
	now := time.Now().Unix()
	for _, p := range pl {
		if len(p.Link) <= 0 {
			continue
		}
		ql = append(ql, PictureQueue{Mid: p.Id, Link: p.Link, CreatedAt: now})
	}
	if len(ql) <= 0 {
		return nil
	}
	return db.Mdb.CreateInBatches(&ql, 100).Error
}

// SyncFilmPicture 同步新采集入栈还未同步的图片
func SyncFilmPicture() {
	SyncFilmPictureContext(context.Background())
}

// SyncFilmPictureContext 在图片边界响应任务停止，未处理的图片保留在队列中。
func SyncFilmPictureContext(ctx context.Context) {
	// 分批取出待同步的图片信息, 直到队列为空
	for ctx.Err() == nil {
		var ql []PictureQueue
		if err := db.Mdb.Order("id ASC").Limit(config.FilmScanSize).Find(&ql).Error; err != nil {
			log.Println("Find PictureQueue Failed: ", err)
			return
		}
		var doneIds []int64
		for _, q := range ql {
			if ctx.Err() != nil {
				break
			}
			doneIds = append(doneIds, q.Id)
			// 判断当前影片是否已经同步过图片, 如果已经同步则直接跳过后续逻辑
			if ExistFileInfoByRid(q.Mid) {
				continue
			}
			// 将图片同步到服务器中
			fileName, err := util.SaveOnlineFile(q.Link, config.FilmPictureUploadDir)
			if err != nil {
				continue
			}
			// 完成同步后将图片信息保存到 Gallery 中
			SaveGallery(FileInfo{
				Link:        fmt.Sprint(config.FilmPictureAccess, fileName),
				Uid:         config.UserIdInitialVal,
				RelevanceId: q.Mid,
				Type:        0,
				Fid:         regexp.MustCompile(`\.[^.]+$`).ReplaceAllString(fileName, ""),
				FileType:    strings.TrimPrefix(filepath.Ext(fileName), "."),
			})
		}
		// 处理完成后移出队列
		if len(doneIds) > 0 {
			if err := db.Mdb.Where("id IN ?", doneIds).Delete(&PictureQueue{}).Error; err != nil {
				log.Println("Delete PictureQueue Failed: ", err)
				return
			}
		}
		if len(ql) < config.FilmScanSize {
			return
		}
	}
}

// ReplaceDetailPic 将影片详情中的图片地址替换为自己的
func ReplaceDetailPic(d *MovieDetail) {
	// 获取主站点信息, 未配置主站点或未开启图片同步时直接返回
	masters := GetCollectSourceListByGrade(MasterCollect)
	if len(masters) <= 0 || !masters[0].SyncPictures {
		return
	}
	if !ExistFileInfoByRid(d.Mid) {
		return
	}
	f := GetFileInfoByRid(d.Mid)
	d.Picture = f.Link
}

// ReplaceBasicDetailPic 替换影片基本数据中的封面图为本地图片
func ReplaceBasicDetailPic(d *MovieBasicInfo) {
	if !ExistFileInfoByRid(d.Id) {
		return
	}
	f := GetFileInfoByRid(d.Id)
	d.Picture = f.Link
}

// 列表共用一次主站配置查询；同一影片有多张封面时沿用 First 的最小主键规则。
func replaceListPictures(movies []MovieDetail) {
	if len(movies) == 0 {
		return
	}
	masters := GetCollectSourceListByGrade(MasterCollect)
	if len(masters) == 0 || !masters[0].SyncPictures {
		return
	}
	mids := make([]int64, 0, len(movies))
	for _, m := range movies {
		mids = append(mids, m.Mid)
	}
	var files []FileInfo
	if err := db.Mdb.Select("relevance_id", "link").Where("relevance_id IN ?", mids).Order("id ASC").Find(&files).Error; err != nil {
		log.Println("批量读取封面失败", err)
		return
	}
	links := make(map[int64]string, len(files))
	for _, f := range files {
		if _, ok := links[f.RelevanceId]; !ok {
			links[f.RelevanceId] = f.Link
		}
	}
	for i, m := range movies {
		if link, ok := links[m.Mid]; ok {
			movies[i].Picture = link
		}
	}
}
