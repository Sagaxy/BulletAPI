package main

import (
	"bulletAPI/internal/database"
	"bulletAPI/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {

	database.Connect()

	r := gin.Default()

	r.GET("/ping", handler.Ping)
	r.POST("/secret", handler.CreateSecret)
	r.GET("/secret/:nickname", handler.GetSecretByNickname)

	r.Run(":8080")
}
