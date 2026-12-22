package controller

import (
	"errors"
	"log"
	"net/http"

	"tripneedii-api-backend/controller/dto"
	"tripneedii-api-backend/service"

	"github.com/gin-gonic/gin"
)

type googleAuthRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

func AuthController(router *gin.Engine) {
	routes := router.Group("/auth")
	{
		routes.POST("/google", googleLoginRegister)
	}
}

func googleLoginRegister(c *gin.Context) {
	var request googleAuthRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุ id_token"})
		return
	}

	authService := service.NewGoogleAuthService()
	user, err := authService.LoginOrRegister(c.Request.Context(), request.IDToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidGoogleToken) || errors.Is(err, service.ErrUnverifiedEmail) {
			message := "Google ID Token ไม่ถูกต้อง"
			if errors.Is(err, service.ErrUnverifiedEmail) {
				message = "อีเมลบัญชี Google ยังไม่ได้รับการยืนยัน"
			}
			c.JSON(http.StatusUnauthorized, gin.H{"error": message})
			return
		}

		log.Printf("Google authentication failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ไม่สามารถเข้าสู่ระบบได้"})
		return
	}

	c.JSON(http.StatusOK, dto.UserInfo{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		AliasName: user.AliasName,
		AvatarURL: user.AvatarURL,
	})
}
