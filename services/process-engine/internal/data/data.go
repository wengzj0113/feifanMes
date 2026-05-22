package data

import (
	"context"
	"fmt"
	"time"

	"feifanMES/services/process-engine/internal/biz"
	"feifanMES/services/process-engine/internal/conf"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// contextTxKey is the context key for propagating a GORM transaction.
type contextTxKey struct{}

// Data holds database and Redis connections.
type Data struct {
	db  *gorm.DB
	rdb *redis.Client
}

// NewData creates a new Data instance connecting to MySQL and Redis.
func NewData(cfg *conf.Bootstrap) (*Data, error) {
	db, err := gorm.Open(mysql.Open(cfg.DB.Source), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	return &Data{db: db, rdb: rdb}, nil
}

// DB returns the GORM DB instance, using an active transaction from the context if present.
func (d *Data) DB(ctx context.Context) *gorm.DB {
	db := d.db
	if tx, ok := ctx.Value(contextTxKey{}).(*gorm.DB); ok {
		db = tx
	}
	return db.WithContext(ctx)
}

// Redis returns the Redis client wrapped as a RedisLocker.
func (d *Data) Redis() biz.RedisLocker {
	return &redisAdapter{rdb: d.rdb}
}

// redisAdapter wraps *redis.Client to satisfy biz.RedisLocker.
type redisAdapter struct {
	rdb *redis.Client
}

func (a *redisAdapter) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return a.rdb.SetNX(ctx, key, value, expiration).Result()
}

func (a *redisAdapter) Del(ctx context.Context, keys ...string) error {
	return a.rdb.Del(ctx, keys...).Err()
}

// gormTx implements biz.Tx by wrapping a GORM transaction.
type gormTx struct {
	db *gorm.DB
}

func (t *gormTx) Commit() error {
	return t.db.Commit().Error
}

func (t *gormTx) Rollback() error {
	return t.db.Rollback().Error
}

// injectTx embeds a GORM transaction into the context.
func injectTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, contextTxKey{}, tx)
}
