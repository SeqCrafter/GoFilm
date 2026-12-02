package system

import (
	"encoding/json"
	"fmt"
	"net/url"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"

	"gorm.io/gorm"
)

const juliangSourceMigrationKey = "migration.collect.juliang.v1"

// MigrateJuliangSource 一次性替换采集源及被移除源的分类映射。
// 不访问网络、不修改影片/本站分类/定时任务；事务失败时不记录完成标记。
func MigrateJuliangSource() error {
	return db.Mdb.Transaction(func(tx *gorm.DB) error {
		var markers []SysConfig
		if err := tx.Where("key = ?", juliangSourceMigrationKey).Limit(1).Find(&markers).Error; err != nil {
			return err
		}
		if len(markers) > 0 {
			return nil
		}
		var configs []SysConfig
		if err := tx.Where("key = ?", config.FilmSourceListKey).Limit(1).Find(&configs).Error; err != nil {
			return err
		}
		var old []FilmSource
		if len(configs) > 0 && configs[0].Value != "" {
			if err := json.Unmarshal([]byte(configs[0].Value), &old); err != nil {
				return fmt.Errorf("采集源配置解析失败, 未执行迁移: %w", err)
			}
		}
		source := FilmSource{Name: "巨量资源", Uri: util.JuliangAPIURL, Grade: MasterCollect,
			ResultModel: JsonResult, CollectType: CollectVideo, State: false, Interval: 2000}
		// 优先保留已配置的巨量主站, 否则保留第一个巨量站点的 ID 与运行设置。
		found := false
		for _, s := range old {
			if util.IsJuliangAPI(s.Uri) && s.Id != "" {
				if !found || s.Grade == MasterCollect {
					source = s
					found = true
				}
				if s.Grade == MasterCollect {
					break
				}
			}
		}
		if source.Id == "" {
			source.Id = util.GenerateSalt()
		}
		// 使用单组智能 M3U8 官方入口, 保留已配置 URL 的全部查询参数。
		u, _ := url.Parse(source.Uri)
		canonical, _ := url.Parse(util.JuliangAPIURL)
		canonical.RawQuery = u.RawQuery
		source.Uri = canonical.String()
		source.Name = "巨量资源"
		source.ResultModel, source.CollectType = JsonResult, CollectVideo
		// 单个来源必须能够写入完整影片; 原巨量附站的同步图片设置维持不变。
		source.Grade = MasterCollect
		// 切换主来源可能存在不同资源站 mid 碰撞; 不继承启用状态,
		// 避免已保存的定时任务在管理员核对分类/影片前自动写入或清空旧库。
		source.State = false
		data, err := json.Marshal([]FilmSource{source})
		if err != nil {
			return err
		}
		if err = tx.Save(&SysConfig{Key: config.FilmSourceListKey, Value: string(data)}).Error; err != nil {
			return err
		}
		for _, s := range old {
			if s.Id != source.Id {
				if err = tx.Where("key = ?", categoryMappingKeyPrefix+s.Id).Delete(&SysConfig{}).Error; err != nil {
					return err
				}
			}
		}
		return tx.Save(&SysConfig{Key: juliangSourceMigrationKey, Value: "done"}).Error
	})
}
