package main

import (
	"fmt"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)


// User 定义底层数据模型
type User struct {
	gorm.Model // 👈 直接用这个，它等价于自动包含了 ID, CreatedAt, UpdatedAt, DeletedAt
	
	SecureID   string `gorm:"type:varchar(64);uniqueIndex"`
	Phone      string `gorm:"type:varchar(20);uniqueIndex"`
	Nickname   string `gorm:"type:varchar(50)"`
	Email      string `gorm:"type:varchar(100)"` // 邮箱
	Gender     string `gorm:"type:varchar(10)"`  // 性别
	Bio        string `gorm:"type:varchar(255)"` // 个人简介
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