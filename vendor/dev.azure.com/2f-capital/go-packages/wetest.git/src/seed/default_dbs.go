package seed

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
	"time"
)

// GormDB is the gorm implementation of the DB interface
type GormDB struct {
	// db is the gorm database used to feed and starve data
	DB *gorm.DB
}

// Feed is used to create data in the database
func (g GormDB) Feed(data interface{}) error {
	return g.DB.Create(data).Error
}

// Starve is used to delete data from the database
func (g GormDB) Starve(data interface{}) error {
	return g.DB.Delete(data).Error
}

// RedisModel is the data type redisDB uses to set and delete data
type RedisModel struct {
	Key      string
	Value    string
	ExpireAt time.Duration
}

// RedisDB is the redis implementation of the DB interface
type RedisDB struct {
	// db is the redis database used to feed and starve data
	DB *redis.Client
}

// Feed is used to create data in the redis database
// data should have type RedisModel else error is returned
func (r RedisDB) Feed(data interface{}) error {
	model, ok := data.(RedisModel)
	if !ok {
		return fmt.Errorf("data must be a type of RedisModel")
	}
	return r.DB.Set(context.Background(), model.Key, model.Value, model.ExpireAt).Err()
}

// Starve is used to delete data from the redis database
// data should have type RedisModel else error is returned
func (r RedisDB) Starve(data interface{}) error {
	model, ok := data.(RedisModel)
	if !ok {
		return fmt.Errorf("data must be a type of RedisModel")
	}
	return r.DB.Del(context.Background(), model.Key).Err()
}
