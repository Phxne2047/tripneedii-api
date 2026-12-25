package system

import (
	"log"
	"os"

	"tripneedii-api-backend/controller"
	"tripneedii-api-backend/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func StartServer() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	gin.SetMode(os.Getenv("GIN_MODE"))
	router := gin.Default()
	router.SetTrustedProxies(nil)

	if err := service.ValidateGoogleAuthConfig(); err != nil {
		log.Fatal(err)
	}
	controller.AuthController(router)

	router.GET("/ping", ping)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server is running on port %s", port)
	router.Run(":" + port)
}

// ฟังก์ชันตอบกลับหน้าต่างแชทเพื่อตรวจสอบสถานะเซิร์ฟเวอร์
func ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
