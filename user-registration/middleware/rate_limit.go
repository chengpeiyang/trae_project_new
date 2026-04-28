package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"user-registration/config"
	"user-registration/utils"
)

type RateLimitOptions struct {
	MaxRequests   int
	WindowSeconds int
	BlockDuration time.Duration
	Prefix        string
	ErrorMessage  string
}

var (
	LoginRateLimitOptions = RateLimitOptions{
		MaxRequests:   5,
		WindowSeconds: 60,
		BlockDuration: 5 * time.Minute,
		Prefix:        "rate_limit:login",
		ErrorMessage:  "登录请求过于频繁",
	}

	RegisterRateLimitOptions = RateLimitOptions{
		MaxRequests:   3,
		WindowSeconds: 60,
		BlockDuration: 10 * time.Minute,
		Prefix:        "rate_limit:register",
		ErrorMessage:  "注册请求过于频繁",
	}

	GlobalRateLimitOptions = RateLimitOptions{
		MaxRequests:   100,
		WindowSeconds: 60,
		BlockDuration: 1 * time.Minute,
		Prefix:        "rate_limit:global",
		ErrorMessage:  "请求过于频繁",
	}
)

func RateLimit(options RateLimitOptions) gin.HandlerFunc {
	return func(c *gin.Context) {
		if config.Redis == nil {
			c.Next()
			return
		}

		ip := utils.GetClientIP(c)
		key := fmt.Sprintf("%s:%s", options.Prefix, ip)

		blockKey := fmt.Sprintf("%s:blocked:%s", options.Prefix, ip)
		blocked, _ := config.Redis.Exists(config.Ctx, blockKey).Result()
		if blocked > 0 {
			ttl, _ := config.Redis.TTL(config.Ctx, blockKey).Result()
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": fmt.Sprintf("%s，请在 %d 秒后重试", options.ErrorMessage, int(ttl.Seconds())),
			})
			c.Abort()
			return
		}

		current, err := config.Redis.Get(config.Ctx, key).Int()
		if err != nil && err != redis.Nil {
			c.Next()
			return
		}

		if current >= options.MaxRequests {
			config.Redis.Set(config.Ctx, blockKey, 1, options.BlockDuration)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": fmt.Sprintf("%s，请在 %d 秒后重试", options.ErrorMessage, int(options.BlockDuration.Seconds())),
			})
			c.Abort()
			return
		}

		pipe := config.Redis.Pipeline()
		pipe.Incr(config.Ctx, key)
		if current == 0 {
			pipe.Expire(config.Ctx, key, time.Duration(options.WindowSeconds)*time.Second)
		}
		_, _ = pipe.Exec(config.Ctx)

		remaining := options.MaxRequests - current - 1
		c.Header("X-RateLimit-Limit", strconv.Itoa(options.MaxRequests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Duration(options.WindowSeconds)*time.Second).Unix(), 10))

		c.Next()
	}
}

func LoginRateLimit() gin.HandlerFunc {
	return RateLimit(LoginRateLimitOptions)
}

func RegisterRateLimit() gin.HandlerFunc {
	return RateLimit(RegisterRateLimitOptions)
}

func GlobalRateLimit() gin.HandlerFunc {
	return RateLimit(GlobalRateLimitOptions)
}
