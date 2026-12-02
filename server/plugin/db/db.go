package db

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"server/config"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

/*
	数据库连接, 本地使用 sqlite(纯go驱动, 无需cgo), 部署使用 postgres
*/

var (
	// Mdb 全局数据库连接
	Mdb *gorm.DB
	// Driver 当前使用的数据库类型 sqlite | postgres
	Driver = config.DBDriver
)

// IsSqlite 当前是否使用 sqlite
func IsSqlite() bool {
	return Driver == "sqlite"
}

// Init 初始化数据库连接
func Init() (err error) {
	level := logger.Warn
	if config.DBLog {
		level = logger.Info
	}
	gormConfig := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, //是否使用 结构体名称作为表名 (关闭自动变复数)
		},
		Logger: logger.Default.LogMode(level),
	}
	switch Driver {
	case "sqlite", "sqlite3":
		Driver = "sqlite"
		Mdb, err = gorm.Open(sqlite.Open(sqliteDsn(config.DBDsn)), gormConfig)
	case "postgres", "postgresql", "pg":
		Driver = "postgres"
		Mdb, err = gorm.Open(postgres.Open(config.DBDsn), gormConfig)
	default:
		return fmt.Errorf("不支持的数据库类型: %s", config.DBDriver)
	}
	if err != nil {
		return err
	}
	sqlDB, err := Mdb.DB()
	if err != nil {
		return err
	}
	if IsSqlite() {
		// sqlite 单写者, 限制连接数避免 database is locked
		sqlDB.SetMaxOpenConns(1)
	} else {
		sqlDB.SetMaxOpenConns(20)
		sqlDB.SetMaxIdleConns(5)
	}
	return sqlDB.Ping()
}

// sqliteDsn 补全sqlite的连接参数, 开启WAL并创建所在目录
func sqliteDsn(dsn string) string {
	if dir := filepath.Dir(dsn); dir != "" && dir != "." {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			if err = os.MkdirAll(dir, os.ModePerm); err != nil {
				log.Println("Create Data Dir Failed: ", err)
			}
		}
	}
	if strings.Contains(dsn, "?") {
		return dsn
	}
	return dsn + "?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
}

// Close 关闭数据库连接
func Close() error {
	if Mdb == nil {
		return nil
	}
	sqlDB, err := Mdb.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// TruncateTable 清空数据表并重置自增ID
func TruncateTable(name string) error {
	if res := Mdb.Exec(fmt.Sprintf("DELETE FROM %s", name)); res.Error != nil {
		return res.Error
	}
	switch Driver {
	case "postgres":
		return Mdb.Exec(fmt.Sprintf("ALTER SEQUENCE IF EXISTS %s_id_seq RESTART WITH 1", name)).Error
	default:
		return Mdb.Exec("DELETE FROM sqlite_sequence WHERE name = ?", name).Error
	}
}
