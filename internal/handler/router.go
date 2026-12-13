package handler

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) *gin.Engine {
	h := New(db)
	r := gin.Default()

	r.POST("/goals", h.CreateGoal)

	return r
}