package config

import (
	"context"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB    *gorm.DB
	Redis *redis.Client
	Ctx   = context.Background()
)

func InitMySQL() {
	var err error
	DB, err = gorm.Open(mysql.Open(AppConfig.MySQL.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		PrepareStmt: true,
	})
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}

	maxIdleConns := AppConfig.MySQL.MaxIdleConns
	if maxIdleConns <= 0 {
		maxIdleConns = 20
	}
	maxOpenConns := AppConfig.MySQL.MaxOpenConns
	if maxOpenConns <= 0 {
		maxOpenConns = 100
	}
	connMaxLifetime := AppConfig.MySQL.ConnMaxLifetime
	if connMaxLifetime <= 0 {
		connMaxLifetime = time.Hour
	}
	connMaxIdleTime := AppConfig.MySQL.ConnMaxIdleTime
	if connMaxIdleTime <= 0 {
		connMaxIdleTime = 30 * time.Minute
	}

	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)

	log.Printf("MySQL connected successfully (MaxIdleConns=%d, MaxOpenConns=%d, ConnMaxLifetime=%v",
		maxIdleConns, maxOpenConns, connMaxLifetime)
}

func InitRedis() {
	poolSize := AppConfig.Redis.PoolSize
	if poolSize <= 0 {
		poolSize = 100
	}
	minIdleConns := AppConfig.Redis.MinIdleConns
	if minIdleConns <= 0 {
		minIdleConns = 10
	}
	maxRetries := AppConfig.Redis.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 3
	}
	dialTimeout := AppConfig.Redis.DialTimeout
	if dialTimeout <= 0 {
		dialTimeout = 5 * time.Second
	}
	readTimeout := AppConfig.Redis.ReadTimeout
	if readTimeout <= 0 {
		readTimeout = 3 * time.Second
	}
	writeTimeout := AppConfig.Redis.WriteTimeout
	if writeTimeout <= 0 {
		writeTimeout = 3 * time.Second
	}
	poolTimeout := AppConfig.Redis.PoolTimeout
	if poolTimeout <= 0 {
		poolTimeout = 4 * time.Second
	}

	Redis = redis.NewClient(&redis.Options{
		Addr:         AppConfig.Redis.Addr(),
		Password:     AppConfig.Redis.Password,
		DB:           AppConfig.Redis.Database,
		PoolSize:     poolSize,
		MinIdleConns: minIdleConns,
		MaxRetries:   maxRetries,
		DialTimeout:  dialTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		PoolTimeout:  poolTimeout,
	})

	_, err := Redis.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Printf("Redis connected successfully (PoolSize=%d, MinIdleConns=%d)", poolSize, minIdleConns)
}
