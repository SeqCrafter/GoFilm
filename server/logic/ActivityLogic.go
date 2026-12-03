package logic

import (
	"errors"
	"math"
	"server/model/system"
	"server/plugin/db"
	"strings"
	"time"

	"gorm.io/gorm/clause"
)

const (
	ActivityDefaultPageSize = 10
	ActivityMaxPageSize     = 50
	ActivityMaxBodyBytes    = 64 * 1024
)

type ActivityLogic struct{}

var AL = &ActivityLogic{}

func NormalizeActivityPage(current, pageSize int) (system.Page, error) {
	if current <= 0 || pageSize <= 0 || pageSize > ActivityMaxPageSize {
		return system.Page{}, errors.New("分页参数必须为正数且每页不超过50条")
	}
	return system.Page{Current: current, PageSize: pageSize}, nil
}

func (a *ActivityLogic) ValidateMovie(mid int64) error {
	if mid <= 0 || !system.ExistMovieDetailByMid(mid) {
		return errors.New("影片不存在")
	}
	return nil
}

func (a *ActivityLogic) mergedDetail(mid int64) (system.MovieDetailVo, error) {
	if err := a.ValidateMovie(mid); err != nil {
		return system.MovieDetailVo{}, err
	}
	if IL != nil {
		detail := IL.GetFilmDetail(mid)
		if detail.Mid == mid {
			return detail, nil
		}
	}
	raw := system.GetDetailByMid(mid)
	var links []system.PlayLinkVo
	if len(raw.PlayList) > 0 {
		links = []system.PlayLinkVo{{Id: "default", Name: "默认线路", LinkList: raw.PlayList[0]}}
	}
	return system.MovieDetailVo{Mid: mid, List: links}, nil
}

func (a *ActivityLogic) ValidateCommentEpisode(mid int64, episode int) error {
	if episode < 0 {
		return errors.New("集数索引不能为负数")
	}
	if err := a.ValidateMovie(mid); err != nil {
		return err
	}
	detail, err := a.mergedDetail(mid)
	if err != nil {
		return err
	}
	if len(detail.List) == 0 {
		return nil
	}
	for _, source := range detail.List {
		if episode < len(source.LinkList) {
			return nil
		}
	}
	return errors.New("集数不存在")
}

func (a *ActivityLogic) ValidateHistoryEpisode(mid int64, sourceID string, episodeIndex int) (string, error) {
	if strings.TrimSpace(sourceID) == "" {
		return "", errors.New("播放源不能为空")
	}
	if episodeIndex < 0 {
		return "", errors.New("集数索引不能为负数")
	}
	detail, err := a.mergedDetail(mid)
	if err != nil {
		return "", err
	}
	for _, source := range detail.List {
		if source.Id == sourceID {
			if episodeIndex >= len(source.LinkList) {
				return "", errors.New("集数不存在")
			}
			return source.LinkList[episodeIndex].Episode, nil
		}
	}
	return "", errors.New("播放源不存在")
}

func normalizeContent(content string) (string, error) {
	content = strings.TrimSpace(content)
	n := len([]rune(content))
	if n < 1 || n > 1000 {
		return "", errors.New("评论内容长度必须为1-1000个字符")
	}
	return content, nil
}

func (a *ActivityLogic) ListComments(mid int64, episode, current, pageSize int) ([]system.CommentInfo, system.Page, error) {
	if err := a.ValidateCommentEpisode(mid, episode); err != nil {
		return nil, system.Page{}, err
	}
	page, err := NormalizeActivityPage(current, pageSize)
	if err != nil {
		return nil, page, err
	}
	query := db.Mdb.Model(&system.Comment{}).Where("mid = ? AND episode = ?", mid, episode)
	var total int64
	if err = query.Count(&total).Error; err != nil {
		return nil, page, err
	}
	page.Total = int(total)
	page.PageCount = int(math.Ceil(float64(page.Total) / float64(page.PageSize)))
	var rows []struct {
		ID        uint
		UserID    uint
		NickName  string
		Content   string
		CreatedAt time.Time
	}
	err = query.Select("comments.id, comments.user_id, users.nick_name, comments.content, comments.created_at").
		Joins("LEFT JOIN users ON users.id = comments.user_id").
		Order("comments.created_at DESC, comments.id DESC").
		Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Scan(&rows).Error
	if err != nil {
		return nil, page, err
	}
	list := make([]system.CommentInfo, 0, len(rows))
	for _, row := range rows {
		list = append(list, system.CommentInfo{ID: row.ID, UserID: row.UserID, NickName: row.NickName, Content: row.Content, CreatedAt: row.CreatedAt})
	}
	return list, page, nil
}

func (a *ActivityLogic) CreateComment(userID uint, mid int64, episode int, content string) error {
	content, err := normalizeContent(content)
	if err != nil {
		return err
	}
	if err = a.ValidateCommentEpisode(mid, episode); err != nil {
		return err
	}
	return db.Mdb.Create(&system.Comment{UserID: userID, Mid: mid, Episode: episode, Content: content}).Error
}

func (a *ActivityLogic) DeleteComment(userID uint, id uint) error {
	var comment system.Comment
	if err := db.Mdb.First(&comment, id).Error; err != nil {
		return errors.New("评论不存在")
	}
	if comment.UserID != userID {
		return errors.New("无权删除该评论")
	}
	return db.Mdb.Delete(&comment).Error
}

func (a *ActivityLogic) FavoriteState(userID uint, mid int64) (bool, error) {
	if err := a.ValidateMovie(mid); err != nil {
		return false, err
	}
	var count int64
	err := db.Mdb.Model(&system.Favorite{}).Where("user_id = ? AND mid = ?", userID, mid).Count(&count).Error
	return count > 0, err
}

func (a *ActivityLogic) SetFavorite(userID uint, mid int64, favorite bool) (bool, error) {
	if mid <= 0 {
		return false, errors.New("影片参数异常")
	}
	if favorite {
		if err := a.ValidateMovie(mid); err != nil {
			return false, err
		}
		err := db.Mdb.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "mid"}}, DoNothing: true}).Create(&system.Favorite{UserID: userID, Mid: mid}).Error
		return err == nil, err
	}
	// 允许移除影片已下架后遗留的收藏记录。
	err := db.Mdb.Where("user_id = ? AND mid = ?", userID, mid).Delete(&system.Favorite{}).Error
	return false, err
}

func (a *ActivityLogic) ListFavorites(userID uint, current, pageSize int) ([]system.FavoriteInfo, system.Page, error) {
	page, err := NormalizeActivityPage(current, pageSize)
	if err != nil {
		return nil, page, err
	}
	query := db.Mdb.Model(&system.Favorite{}).Where("user_id = ?", userID)
	var total int64
	if err = query.Count(&total).Error; err != nil {
		return nil, page, err
	}
	page.Total = int(total)
	page.PageCount = int(math.Ceil(float64(page.Total) / float64(page.PageSize)))
	var favorites []system.Favorite
	err = query.Order("created_at DESC, id DESC").Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Find(&favorites).Error
	if err != nil {
		return nil, page, err
	}
	ids := make([]int64, 0, len(favorites))
	for _, item := range favorites {
		ids = append(ids, item.Mid)
	}
	basic := system.GetBasicInfoByIds(ids)
	byID := make(map[int64]system.MovieBasicInfo, len(basic))
	for _, movie := range basic {
		byID[movie.Id] = movie
	}
	list := make([]system.FavoriteInfo, 0, len(favorites))
	for _, item := range favorites {
		list = append(list, system.FavoriteInfo{Mid: item.Mid, Movie: byID[item.Mid], CreatedAt: item.CreatedAt})
	}
	return list, page, nil
}

func validateProgress(progress, duration float64) error {
	if math.IsNaN(progress) || math.IsInf(progress, 0) || math.IsNaN(duration) || math.IsInf(duration, 0) || progress < 0 || duration < 0 {
		return errors.New("进度和时长必须为非负有限数字")
	}
	if duration > 0 && progress > duration {
		return errors.New("进度不能超过时长")
	}
	return nil
}

func (a *ActivityLogic) UpsertHistory(userID uint, mid int64, sourceID string, episodeIndex int, episode string, progress, duration float64) (system.WatchHistory, error) {
	if err := validateProgress(progress, duration); err != nil {
		return system.WatchHistory{}, err
	}
	actualEpisode, err := a.ValidateHistoryEpisode(mid, sourceID, episodeIndex)
	if err != nil {
		return system.WatchHistory{}, err
	}
	if strings.TrimSpace(episode) == "" {
		episode = actualEpisode
	}
	now := time.Now()
	item := system.WatchHistory{UserID: userID, Mid: mid, SourceID: strings.TrimSpace(sourceID), EpisodeIndex: episodeIndex, Episode: episode, Progress: progress, Duration: duration, UpdatedAt: now}
	err = db.Mdb.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "mid"}}, DoUpdates: clause.AssignmentColumns([]string{"source_id", "episode_index", "episode", "progress", "duration", "updated_at"})}).Create(&item).Error
	return item, err
}

func (a *ActivityLogic) ListHistory(userID uint, current, pageSize int) ([]system.HistoryInfo, system.Page, error) {
	page, err := NormalizeActivityPage(current, pageSize)
	if err != nil {
		return nil, page, err
	}
	query := db.Mdb.Model(&system.WatchHistory{}).Where("user_id = ?", userID)
	var total int64
	if err = query.Count(&total).Error; err != nil {
		return nil, page, err
	}
	page.Total = int(total)
	page.PageCount = int(math.Ceil(float64(page.Total) / float64(page.PageSize)))
	var items []system.WatchHistory
	err = query.Order("updated_at DESC, id DESC").Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Find(&items).Error
	if err != nil {
		return nil, page, err
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.Mid)
	}
	basic := system.GetBasicInfoByIds(ids)
	byID := make(map[int64]system.MovieBasicInfo, len(basic))
	for _, movie := range basic {
		byID[movie.Id] = movie
	}
	list := make([]system.HistoryInfo, 0, len(items))
	for _, item := range items {
		list = append(list, system.HistoryInfo{WatchHistory: item, Movie: byID[item.Mid]})
	}
	return list, page, nil
}

func (a *ActivityLogic) FindHistory(userID uint, mid int64) (*system.HistoryInfo, error) {
	if err := a.ValidateMovie(mid); err != nil {
		return nil, err
	}
	var item system.WatchHistory
	// 没有观看历史是正常状态，使用 Find 避免 First 产生 record not found 日志。
	result := db.Mdb.Where("user_id = ? AND mid = ?", userID, mid).Limit(1).Find(&item)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &system.HistoryInfo{WatchHistory: item, Movie: system.GetBasicInfoByMid(mid)}, nil
}

func (a *ActivityLogic) DeleteHistory(userID uint, mid int64) error {
	if mid <= 0 {
		return errors.New("影片参数异常")
	}
	// 历史记录独立于影片数据，允许用户清理影片已下架后留下的记录。
	return db.Mdb.Where("user_id = ? AND mid = ?", userID, mid).Delete(&system.WatchHistory{}).Error
}

func (a *ActivityLogic) ClearHistory(userID uint) error {
	return db.Mdb.Where("user_id = ?", userID).Delete(&system.WatchHistory{}).Error
}
