package main

import (
	"fmt"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User 数据模型 (GORM 会根据这个结构体自动在 MySQL 建表)
type User struct {
	ID       uint   `gorm:"primaryKey" json:"internal_id"`                 // MySQL主键
	SecureID string `gorm:"type:varchar(64);uniqueIndex" json:"secure_id"` // 安全混淆ID，加唯一索引
	Phone    string `gorm:"type:varchar(20);uniqueIndex" json:"phone"`     // 手机号，加唯一索引
	Nickname string `gorm:"type:varchar(50)" json:"nickname"`              // 昵称
}

var DB *gorm.DB

// InitMySQL 初始化 MySQL 连接
func InitMySQL() {
	// 从 Docker 环境变量获取数据库地址
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		// 本地测试时的默认容灾地址
		dsn = "root:root1234@tcp(127.0.0.1:3306)/user_center?charset=utf8mb4&parseTime=True&loc=Local"
	}

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("❌ MySQL 连接失败: " + err.Error())
	}

	// 自动迁移：如果 MySQL 里没有 users 表，自动帮我们建好表结构
	err = DB.AutoMigrate(&User{})
	if err != nil {
		panic("❌ 数据库表结构迁移失败: " + err.Error())
	}

	fmt.Println("✅ MySQL 数据库连接并自动建表成功！")
}