package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"juken/server-go/internal/model"
)

type Handler struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

type CreateGoalRequest struct {
	Title string `json:"title" binding:"required"`
}

func (h *Handler) CreateGoal(c *gin.Context) {
	userID := c.Param("userID")

	var req CreateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	goal := model.Goal{
		UserID: userID,
		Title:  req.Title,
	}

	if err := h.db.Create(&goal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "目標の作成に失敗しました"})
		return
	}

	c.JSON(http.StatusCreated, goal)
}