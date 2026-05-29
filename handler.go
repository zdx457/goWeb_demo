package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"

	"gorm.io/gorm"
)

// 生成安全的随机ID
func generateSecureID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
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

// 登录接口逻辑
func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.Code != "000000" {
		http.Error(w, `{"error": "验证码不正确"}`, http.StatusUnauthorized)
		return
	}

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
	json.NewEncoder(w).Encode(map[string]string{
		"user_id":  user.SecureID,
		"phone":    user.Phone,
		"nickname": user.Nickname,
	})
}

// 个人资料接口逻辑 (展现了经典的高并发【缓存旁路】设计)
func profileHandler(w http.ResponseWriter, r *http.Request) {
	secureID := r.Header.Get("X-User-ID")
	if secureID == "" {
		http.Error(w, `{"error": "未登录"}`, http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// 处理 GET：查询资料
	if r.Method == http.MethodGet {
		// 1. 第一步：先查 Redis 缓存
		user, err := GetUserCache(secureID)
		if err == nil {
			fmt.Println("🚀 命中 Redis 缓存返回！") // 打印日志方便你观察
		} else {
			// 2. 第二步：缓存没命中，去查 MySQL 数据库
			var dbUser User
			if err := DB.Where("secure_id = ?", secureID).First(&dbUser).Error; err != nil {
				http.Error(w, `{"error": "无效的用户身份"}`, http.StatusUnauthorized)
				return
			}
			user = &dbUser
			// 3. 第三步：查到后，回写到 Redis 里，方便下次极速读取
			SetUserCache(user)
			fmt.Println("🐢 查底层 MySQL 数据库并回写缓存！")
		}

		json.NewEncoder(w).Encode(map[string]string{
			"user_id":  user.SecureID,
			"phone":    user.Phone,
			"nickname": user.Nickname,
		})
		return
	}

	// 处理 POST/PUT：更新资料
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		var req struct {
			Nickname string `json:"nickname"`
		}
		json.NewDecoder(r.Body).Decode(&req)

		// 1. 更新底层 MySQL 数据库
		DB.Model(&User{}).Where("secure_id = ?", secureID).Update("nickname", req.Nickname)
		
		// 2. 核心细节：数据更新后，立刻删除或更新对应的 Redis 缓存，防止查到旧数据
		DeleteUserCache(secureID) 

		json.NewEncoder(w).Encode(map[string]string{"message": "昵称更新成功"})
		return
	}
}