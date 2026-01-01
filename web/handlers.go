package web

import (
	"net/http"

	"github.com/ahmed/booklibrary/auth"
	"github.com/ahmed/booklibrary/models"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	authService *models.AuthService
	sessionManager *auth.SessionManager
}

func NewHandlers(authService *models.AuthService, sessionManager *auth.SessionManager) *Handlers {
	return &Handlers{
		authService:   authService,
		sessionManager: sessionManager,
	}
}

// HomeHandler handles the home page
func (h *Handlers) HomeHandler(c *gin.Context) {
	session := sessions.Default(c)
	userID := session.Get("user_id")

	if userID == nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "home.tmpl", gin.H{
		"title": "Book Library - Home",
		"userID": userID,
	})
}

// LoginHandler handles the login page
func (h *Handlers) LoginHandler(c *gin.Context) {
	if c.Request.Method == "GET" {
		c.HTML(http.StatusOK, "login.tmpl", gin.H{
			"title": "Login",
		})
		return
	}

	username := c.PostForm("username")
	password := c.PostForm("password")

	user, err := h.authService.Login(username, password)
	if err != nil {
		c.HTML(http.StatusOK, "login.tmpl", gin.H{
			"title":   "Login",
			"error":   "Invalid username or password",
			"username": username,
		})
		return
	}

	session := sessions.Default(c)
	sessionToken, err := h.sessionManager.CreateSession(user.ID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.tmpl", gin.H{
			"error": "Failed to create session",
		})
		return
	}

	session.Set("session_token", sessionToken)
	session.Set("user_id", user.ID)
	session.Save()

	c.Redirect(http.StatusFound, "/")
}

// LogoutHandler handles user logout
func (h *Handlers) LogoutHandler(c *gin.Context) {
	session := sessions.Default(c)
	sessionToken := session.Get("session_token")
	if sessionToken != nil {
		h.sessionManager.DeleteSession(sessionToken.(string))
	}

	session.Delete("session_token")
	session.Delete("user_id")
	session.Save()

	c.Redirect(http.StatusFound, "/login")
}

// RegisterHandler handles user registration
func (h *Handlers) RegisterHandler(c *gin.Context) {
	if c.Request.Method == "GET" {
		c.HTML(http.StatusOK, "register.tmpl", gin.H{
			"title": "Register",
		})
		return
	}

	username := c.PostForm("username")
	email := c.PostForm("email")
	password := c.PostForm("password")

	_, err := h.authService.Register(username, email, password)
	if err != nil {
		c.HTML(http.StatusOK, "register.tmpl", gin.H{
			"title": "Register",
			"error":  err.Error(),
			"user":   gin.H{"username": username, "email": email},
		})
		return
	}

	c.Redirect(http.StatusFound, "/login")
}
