package data

import (
	"fmt"

	"feifanMES/services/data-center/internal/conf"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"feifanMES/services/data-center/internal/biz"
)

// Data holds the database connection.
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

	// AutoMigrate all models including BOM/Routing added in v3.0 alignment
	err = db.AutoMigrate(
		&biz.BOM{},
		&biz.BOMLine{},
		&biz.Routing{},
		&biz.RoutingStep{},
		// Add other models as needed
	)
	if err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	return &Data{DB: db}, nil
}
