package main

import (
	"log"
	"os"

	"github.com/ahmed/booklibrary/auth"
	"github.com/ahmed/booklibrary/models"
	"github.com/ahmed/booklibrary/web"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize services
	authService := models.NewAuthService()
	sessionManager := auth.NewSessionManager()
	handlers := web.NewHandlers(authService, sessionManager)

	// Set up the router
	router := gin.Default()

	// Set up session store
	store := cookie.NewStore([]byte("secret"))
	router.Use(sessions.Sessions("booklibrary", store))

	// Load templates
	router.LoadHTMLGlob("web/templates/*.tmpl")

	// Static files
	router.Static("/static", "./static")

	// Routes
	router.GET("/", handlers.HomeHandler)
	router.GET("/login", handlers.LoginHandler)
	router.POST("/login", handlers.LoginHandler)
	router.GET("/register", handlers.RegisterHandler)
	router.POST("/register", handlers.RegisterHandler)
	router.GET("/logout", handlers.LogoutHandler)

	// Start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
