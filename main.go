package main

import (
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"juken/server-go/internal/handler"
	"juken/server-go/internal/model"
)

func main() {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		log.Fatal("MYSQL_DSN environment variable is required")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB接続に失敗しました:", err)
	}

	// Goal テーブルを自動作成
	if err := db.AutoMigrate(&model.Goal{}); err != nil {
		log.Fatal("マイグレーションに失敗しました:", err)
	}

	r := handler.NewRouter(db)
	if err := r.Run(":18080"); err != nil {
		log.Fatal("サーバー起動に失敗しました:", err)
	}
}
