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

// ==================== 验证码相关 Redis 操作 ====================

// 1. 设置 60 秒防刷锁 (SetNX 机制：如果 key 不存在才能设置成功)
func SetSmsLock(phone string) bool {
	// 设置 60 秒过期，如果成功返回 true，说明 60 秒内没发过
	success, _ := RDB.SetNX(ctx, "sms_lock:"+phone, "locked", 60*time.Second).Result()
	return success
}

// 2. 将生成的验证码存入 Redis (设置 5 分钟过期 TTL)
func SetVerifyCode(phone string, code string) {
	RDB.Set(ctx, "verify_code:"+phone, code, 5*time.Minute)
}

// 3. 从 Redis 中读取验证码
func GetVerifyCode(phone string) (string, error) {
	return RDB.Get(ctx, "verify_code:"+phone).Result()
}

// 4. 用完即焚：验证成功后立刻删除验证码，防止抓包重放攻击
func DeleteVerifyCode(phone string) {
	RDB.Del(ctx, "verify_code:"+phone)
}