package system

import (
	"log"
	"server/config"
	"server/plugin/cache"
	"server/plugin/db"
	"time"
)

/*
	SysConfig 系统配置的键值存储
	原项目中存放在 redis 中的分类树, 站点配置, 轮播数据, 采集站列表, 定时任务, 接口缓存等数据统一落地到该表
*/

// SysConfig 系统配置
type SysConfig struct {
	Key       string `gorm:"primaryKey;size:191" json:"key"` // 配置标识
	Value     string `gorm:"type:text" json:"value"`         // 配置内容, JSON 字符串
	ExpiresAt int64  `json:"expiresAt"`                      // 过期时间戳, 0 表示长期有效
}

// TableName 设置表名
func (sc *SysConfig) TableName() string {
	return config.SysConfigTableName
}

// CreateSysConfigTable 创建系统配置表
func CreateSysConfigTable() {
	if !db.Mdb.Migrator().HasTable(&SysConfig{}) {
		if err := db.Mdb.AutoMigrate(&SysConfig{}); err != nil {
			log.Println("Create Table SysConfig Failed: ", err)
		}
	}
}

// KVSet 保存配置项, ttl <= 0 表示长期有效
func KVSet(key, value string, ttl time.Duration) error {
	item := SysConfig{Key: key, Value: value}
	if ttl > 0 {
		item.ExpiresAt = time.Now().Add(ttl).Unix()
	}
	err := db.Mdb.Save(&item).Error
	if err == nil && (key == config.CategoryTreeKey || key == config.BannersKey) {
		ClearPublicCache()
	}
	return err
}

// KVGet 读取配置项, 不存在或已过期时返回空字符串
func KVGet(key string) string {
	// 只缓存公开且很小的配置；站点配置含私钥，采集源可能含凭据，不放入 Redis。
	if key == config.CategoryTreeKey || key == config.BannersKey {
		value, _ := cache.Remember("config:"+key, 30*time.Minute, func() (string, error) {
			return kvGet(key), nil
		})
		return value
	}
	return kvGet(key)
}

func kvGet(key string) string {
	// 使用 Limit(1).Find 而不是 First: 配置项不存在属于正常情况, First 会让 gorm 打印 "record not found" 日志
	var items []SysConfig
	if err := db.Mdb.Where("key = ?", key).Limit(1).Find(&items).Error; err != nil || len(items) == 0 {
		return ""
	}
	item := items[0]
	if item.ExpiresAt > 0 && item.ExpiresAt < time.Now().Unix() {
		KVDel(key)
		return ""
	}
	return item.Value
}

// KVExists 配置项是否存在且未过期
func KVExists(key string) bool {
	return len(KVGet(key)) > 0
}

// KVDel 删除配置项
func KVDel(key string) {
	if err := db.Mdb.Where("key = ?", key).Delete(&SysConfig{}).Error; err != nil {
		log.Println("Delete SysConfig Failed: ", err)
		return
	}
	if key == config.CategoryTreeKey || key == config.BannersKey || key == config.IndexCacheKey {
		cache.Invalidate()
	}
}

// ClearPublicCache 兼容删除旧首页数据库缓存，并使 Redis 热点公共数据同步失效。
func ClearPublicCache() {
	cache.Invalidate()
	if err := db.Mdb.Where("key = ?", config.IndexCacheKey).Delete(&SysConfig{}).Error; err != nil {
		log.Println("Delete IndexCache Failed: ", err)
	}
}
