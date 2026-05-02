package data

import (
	"feifanMES/services/notification-center/internal/conf"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Data holds the database connection for the notification center.
type Data struct {
	DB *gorm.DB
}

// NewData creates a new Data instance and connects to the database.
func NewData(c *conf.Database) (*Data, error) {
	db, err := gorm.Open(mysql.Open(c.Source), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}
	return &Data{DB: db}, nil
}
