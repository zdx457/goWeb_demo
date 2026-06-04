package main

import (
	cryptoRand "crypto/rand" // 原来的 crypto/rand 改个别名防冲突
	"encoding/hex"
	"encoding/json"
	"fmt"
	mathRand "math/rand"     // 引入 math/rand 用于生成 6 位数字验证码
	"net/http"
	"time"                   // 引入 time 包

	"gorm.io/gorm"
)

// 修改一下原来的 generateSecureID 函数，适应新的别名
func generateSecureID() string {
	bytes := make([]byte, 16)
	cryptoRand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// CORS 中间件
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-User-ID")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

// 接口：发送短信验证码
func sendSmsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Phone string `json:"phone"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.Phone == "" || len(req.Phone) != 11 {
		http.Error(w, `{"error": "无效的手机号"}`, http.StatusBadRequest)
		return
	}

	// 1. 安全防御：检查 60 秒防刷锁
	if !SetSmsLock(req.Phone) {
		http.Error(w, `{"error": "发送太频繁，请 60 秒后再试"}`, http.StatusTooManyRequests)
		return
	}

	// 2. 生成 6 位随机验证码
	mathRand.Seed(time.Now().UnixNano())
	code := fmt.Sprintf("%06v", mathRand.Int31n(1000000))

	// 3. 存入 Redis，设置 5 分钟有效
	SetVerifyCode(req.Phone, code)

	// 4. 模拟发送短信 (如果以后真要发短信，就把阿里云 SDK 塞到这里)
	fmt.Println("=================================================")
	fmt.Printf("📢 【短信模拟】您正在操作登录，验证码是: %s (5分钟内有效)\n", code)
	fmt.Println("=================================================")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "验证码发送成功"})
}

// 登录接口逻辑
func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	// ---------------- 核心安全逻辑：验证码校验 ----------------
	// 增加超级白名单测试账号 (严格校验手机号和验证码必须同时满足)
	isTestAccount := (req.Phone == "00000000000" && req.Code == "000000")

	// 如果不是测试账号，才去 Redis 里走真实的校验逻辑
	if !isTestAccount {
		// 1. 去 Redis 读取系统下发的真实验证码
		validCode, err := GetVerifyCode(req.Phone)
		
		// 2. 判断：查不到(已过期) 或 不匹配
		if err != nil || validCode != req.Code { 
			http.Error(w, `{"error": "验证码错误或已过期"}`, http.StatusUnauthorized)
			return
		}
		
		// 3. 验证通过，马上执行“阅后即焚”，删除 Redis 里的验证码
		DeleteVerifyCode(req.Phone)
	} else {
		// 终端打印提示，方便开发者在后台知道有人用了后门
		fmt.Println("⚠️ 触发超级测试白名单账号登录！")
	}
	// --------------------------------------------------------

	var user User
	// 去 MySQL 查询该手机号是否存在
	err := DB.Where("phone = ?", req.Phone).First(&user).Error

	if err == gorm.ErrRecordNotFound {
		// 新用户注册
		user = User{
			SecureID: generateSecureID(),
			Phone:    req.Phone,
			Nickname: "新用户_" + req.Phone[len(req.Phone)-4:], // 取手机号后4位
		}
		DB.Create(&user) // 保存到 MySQL
	}

	// 将最新用户信息写入 Redis 缓存
	SetUserCache(&user)

	w.Header().Set("Content-Type", "application/json")
	// 🌟 修复完善：确保登录成功时，把数据库里的最新资料全部返回给前端
	json.NewEncoder(w).Encode(map[string]string{
		"user_id":  user.SecureID,
		"phone":    user.Phone,
		"nickname": user.Nickname,
		"email":    user.Email,  // 把这三个字段补上
		"gender":   user.Gender, // 否则重新登录后，前端输入框会变空白
		"bio":      user.Bio,
	})
}

// 个人资料接口逻辑 (展现了经典的高并发【缓存旁路】设计)
// 个人资料接口逻辑 (查询与更新完整版)
func profileHandler(w http.ResponseWriter, r *http.Request) {
	secureID := r.Header.Get("X-User-ID")
	if secureID == "" {
		http.Error(w, `{"error": "未登录"}`, http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// 1. 处理 GET：获取个人完整信息
	if r.Method == http.MethodGet {
		user, err := GetUserCache(secureID)
		if err != nil {
			var dbUser User
			if err := DB.Where("secure_id = ?", secureID).First(&dbUser).Error; err != nil {
				http.Error(w, `{"error": "无效的用户身份"}`, http.StatusUnauthorized)
				return
			}
			user = &dbUser
			SetUserCache(user) // 回写缓存
			fmt.Println("🐢 查底层 MySQL 并回写缓存！")
		} else {
			fmt.Println("🚀 命中 Redis 缓存返回！")
		}

		// 把所有字段都打包发给前端
		json.NewEncoder(w).Encode(map[string]string{
			"user_id":  user.SecureID,
			"phone":    user.Phone,
			"nickname": user.Nickname,
			"email":    user.Email,  // 新增
			"gender":   user.Gender, // 新增
			"bio":      user.Bio,    // 新增
		})
		return
	}

	// 2. 处理 POST/PUT：保存/修改个人信息
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		// 定义前端传过来的数据结构
		var req struct {
			Nickname string `json:"nickname"`
			Email    string `json:"email"`
			Gender   string `json:"gender"`
			Bio      string `json:"bio"`
		}
		json.NewDecoder(r.Body).Decode(&req)

		// 使用 GORM 的 Updates 方法一次性更新多个字段
		DB.Model(&User{}).Where("secure_id = ?", secureID).Updates(User{
			Nickname: req.Nickname,
			Email:    req.Email,
			Gender:   req.Gender,
			Bio:      req.Bio,
		})
		
		// 🌟 核心防踩坑：数据更新了，千万记得删掉旧的 Redis 缓存！
		DeleteUserCache(secureID) 

		json.NewEncoder(w).Encode(map[string]string{"message": "个人资料保存成功"})
		return
	}
}