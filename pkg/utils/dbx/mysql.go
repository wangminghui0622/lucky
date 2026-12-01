package dbx

import (
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Config MySQL 连接配置。
type Config struct {
	DataSource             string `json:",optional"`
	MaxOpenConns           int    `json:",default=100"`
	MaxIdleConns           int    `json:",default=20"`
	ConnMaxLifetimeSeconds int    `json:",default=300"`
}

func Open(c Config) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(c.DataSource), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if c.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(c.MaxOpenConns)
	}
	if c.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	}
	if c.ConnMaxLifetimeSeconds > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(c.ConnMaxLifetimeSeconds) * time.Second)
	}
	return db, nil
}
