package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client
var ctx = context.Background()

// InitRedis 初始化 Redis 连接
func InitRedis() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}

	RDB = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // 没设密码就留空
		DB:       0,  // 使用默认的0号库
	})

	// 测试连通性
	_, err := RDB.Ping(ctx).Result()
	if err != nil {
		panic("❌ Redis 连接失败: " + err.Error())
	}

	fmt.Println("✅ Redis 缓存服务器连接成功！")
}

// SetUserCache 写入缓存 (序列化为 JSON)
func SetUserCache(user *User) {
	data, _ := json.Marshal(user)
	// 缓存过期时间设为 1 小时
	RDB.Set(ctx, "user:"+user.SecureID, data, time.Hour)
}

// GetUserCache 读取缓存
func GetUserCache(secureID string) (*User, error) {
	val, err := RDB.Get(ctx, "user:"+secureID).Result()
	if err != nil {
		return nil, err // 缓存未命中 (redis.Nil)
	}
	var user User
	json.Unmarshal([]byte(val), &user)
	return &user, nil
}

// DeleteUserCache 删除缓存（用于数据更新时清理旧缓存）
func DeleteUserCache(secureID string) {
	RDB.Del(ctx, "user:"+secureID)
}