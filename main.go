// main.go
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	// "io"
	"log"
	"net/http"
	"os"
	"sync"
)

// ==================== 1. 数据模型与数据库引擎 ====================

type User struct {
	InternalID int    `json:"internal_id"` // 内部自增ID，绝不暴露给前端
	SecureID   string `json:"secure_id"`   // 安全的混淆ID，用于前后端交互
	Phone      string `json:"phone"`       // 手机号
	Nickname   string `json:"nickname"`    // 昵称
}

type FileDatabase struct {
	mu        sync.RWMutex
	Users     map[int]*User  `json:"users"`      // InternalID -> User
	PhoneMap  map[string]int `json:"phone_map"`  // Phone -> InternalID (快速校验手机号)
	SecureMap map[string]int `json:"secure_map"` // SecureID -> InternalID (通过令牌找用户)
	NextID    int            `json:"next_id"`
}

var db *FileDatabase
const dataFile = "data.json"

// 初始化并加载本地文件数据库
func initDB() {
	db = &FileDatabase{
		Users:     make(map[int]*User),
		PhoneMap:  make(map[string]int),
		SecureMap: make(map[string]int),
		NextID:    1,
	}
	file, err := os.ReadFile(dataFile)
	if err == nil {
		json.Unmarshal(file, db)
		fmt.Println("✅ 成功加载本地数据文件:", dataFile)
	} else {
		fmt.Println("ℹ️ 未发现历史数据，已创建新数据库实例")
	}
}

// 将数据持久化到文件
func saveDB() error {
	// 创建logs文件夹，不存在就新建，0755是文件夹权限
	err := os.MkdirAll("./logs", 0755)
	if err != nil {
		return err // 创建文件夹失败，把错误返回
	}
	// 将内存里的db数据格式化转为json字节数组
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err // json转换失败返回错误
	}
	// 把json数据写入 logs/data.json 文件，0644是文件读写权限
	err = os.WriteFile("./logs/data.json", data, 0644)
	return err // 返回文件写入的错误，成功就是nil
}

// 生成安全的随机ID
func generateSecureID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// ==================== 2. 接口交互结构体 ====================

type LoginReq struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type UpdateNameReq struct {
	Nickname string `json:"nickname"`
}

type UserResp struct {
	SecureID string `json:"user_id"`
	Phone    string `json:"phone"`
	Nickname string `json:"nickname"`
}

// ==================== 3. 业务处理函数 ====================

// CORS 中间件，允许跨域请求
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

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginReq
	json.NewDecoder(r.Body).Decode(&req)

	// 核心逻辑：写死验证码 000000
	if req.Code != "000000" {
		http.Error(w, `{"error": "验证码不正确"}`, http.StatusUnauthorized)
		return
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	var user *User
	id, exists := db.PhoneMap[req.Phone]
	if exists {
		// 老用户登录
		user = db.Users[id]
	} else {
		// 新用户注册
		user = &User{
			InternalID: db.NextID,
			SecureID:   generateSecureID(),
			Phone:      req.Phone,
			Nickname:   fmt.Sprintf("新用户_%d", db.NextID),
		}
		db.Users[user.InternalID] = user
		db.PhoneMap[user.Phone] = user.InternalID
		db.SecureMap[user.SecureID] = user.InternalID
		db.NextID++
		saveDB() // 持久化到文件
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(UserResp{
		SecureID: user.SecureID,
		Phone:    user.Phone,
		Nickname: user.Nickname,
	})
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	secureID := r.Header.Get("X-User-ID")
	if secureID == "" {
		http.Error(w, `{"error": "未登录"}`, http.StatusUnauthorized)
		return
	}

	db.mu.RLock()
	internalID, exists := db.SecureMap[secureID]
	if !exists {
		db.mu.RUnlock()
		http.Error(w, `{"error": "无效的用户身份"}`, http.StatusUnauthorized)
		return
	}
	user := db.Users[internalID]
	db.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")

	// 处理 GET 请求：查询昵称
	if r.Method == http.MethodGet {
		json.NewEncoder(w).Encode(UserResp{
			SecureID: user.SecureID,
			Phone:    user.Phone,
			Nickname: user.Nickname,
		})
		return
	}

	// 处理 POST/PUT 请求：更新昵称
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		var req UpdateNameReq
		json.NewDecoder(r.Body).Decode(&req)
		
		db.mu.Lock()
		user.Nickname = req.Nickname
		saveDB() // 持久化到文件
		db.mu.Unlock()

		json.NewEncoder(w).Encode(map[string]string{"message": "昵称更新成功"})
		return
	}
}

func main() {
	initDB()

	// 注册 API 路由
	http.HandleFunc("/api/login", enableCORS(loginHandler))
	http.HandleFunc("/api/profile", enableCORS(profileHandler))

	// 托管前端页面
	http.Handle("/", http.FileServer(http.Dir("./frontend")))

	fmt.Println("🚀 User Center 服务已启动！监听端口 0.0.0.0:8080")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", nil))
}