package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// 1. 初始化各类基础组件
	InitMySQL()
	InitRedis()

	// 2. 注册 API 路由
	http.HandleFunc("/api/sms/send", enableCORS(sendSmsHandler)) // 👈 新增这行，注册发短信接口
	http.HandleFunc("/api/login", enableCORS(loginHandler))
	http.HandleFunc("/api/profile", enableCORS(profileHandler))

	// 3. 托管前端页面
	http.Handle("/", http.FileServer(http.Dir("./frontend")))

	// 4. 启动服务
	fmt.Println("🚀 极简企业级 User Center 服务已启动！监听端口 0.0.0.0:8080")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", nil))
}