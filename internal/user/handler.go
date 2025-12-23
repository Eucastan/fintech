package user

import (
	"github.com/Eucastan/fintech/internal/middleware"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Handler struct {
	srvc *Service
}

func NewHandler(srvc *Service) *Handler {
	return &Handler{
		srvc: srvc,
	}
}

func (h *Handler) RegisterHandler(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()}) // Friendlier error
		return
	}
	user := &User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	if err := h.srvc.Register(user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Registration failed: " + err.Error()}) // Friendlier
		return
	}

	response := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Registered successfully",
		"user":    response,
	})
}

func (h *Handler) LoginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}
	user, token, err := h.srvc.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed: invalid credentials"})
		return
	}

	response := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
		"user":    response,
	})
}

func (h *Handler) ProfileHandler(c *gin.Context) {
	userID := middleware.GetUser(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in context"})
		return
	}
	user, err := h.srvc.GetProfile(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}

	response := UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
	c.JSON(http.StatusOK, gin.H{
		"user": response,
	})
}
