package handler

import (
	"net/http"

	"bulletAPI/internal/database"
	"bulletAPI/internal/model"
	"bulletAPI/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Request struct {
	Nickname string `json:"nickname" binding:"required"`
	Key      string `json:"key" binding:"required"`
}

// POST /secret
func CreateSecret(c *gin.Context) {
	var req Request

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	encrypted, err := service.EncryptKey(req.Key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encrypt key"})
		return
	}

	secret := model.Secret{
		Nickname:     req.Nickname,
		KeyEncrypted: encrypted,
	}

	database.DB.Create(&secret)

	c.JSON(http.StatusOK, gin.H{
		"message": "saved successfully",
	})
}

// GET /secret/:nickname
func GetSecretByNickname(c *gin.Context) {
	nickname := c.Param("nickname")

	var secret model.Secret
	if err := database.DB.Where("nickname = ?", nickname).First(&secret).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "nickname not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch secret"})
		return
	}

	plainKey, err := service.DecryptKey(secret.KeyEncrypted)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decrypt key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"nickname": secret.Nickname,
		"key":      plainKey,
	})
}

// GET /ping
func Ping(c *gin.Context) {
	c.JSON(200, gin.H{"message": "pong"})
}
