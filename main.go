package main

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"juken/server-go/internal/handler"
	"juken/server-go/internal/model"
)

func main() {
	db, err := gorm.Open(sqlite.Open("goal.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("DB接続に失敗しました:", err)
	}

	// Goal テーブルを自動作成
	if err := db.AutoMigrate(&model.Goal{}); err != nil {
		log.Fatal("マイグレーションに失敗しました:", err)
	}

	r := handler.NewRouter(db)
	if err := r.Run(":8080"); err != nil {
		log.Fatal("サーバー起動に失敗しました:", err)
	}
}