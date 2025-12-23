package transaction

import (
	"net/http"
	"strconv"

	"github.com/Eucastan/fintech/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

type TransferRequest struct {
	ToWalletID uint  `json:"to_wallet_id" binding:"required"`
	Amount     int64 `json:"amount" binding:"required,gt=0"`
}

type ReverseRequest struct {
	OriginalRef string `json:"original_ref" binding:"required"`
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Transfer(c *gin.Context) {
	userID := middleware.GetUser(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in context"})
		return
	}

	var req TransferRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	idemKey := c.GetHeader("Idempotency-Key")
	if idemKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Idempotency-Key required"})
		return
	}

	ref, err := h.service.TransferFromUser(userID, req.ToWalletID, req.Amount, idemKey)

	if err != nil {
		status := http.StatusInternalServerError
		msg := err.Error()

		if msg == "insufficient funds" || msg == "cannot transfer to self" {
			status = http.StatusBadRequest
		}

		c.JSON(status, gin.H{"error": msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reference": ref,
		"status":    "success",
	})
}

func (h *Handler) ReverseHandler(c *gin.Context) {
	var req ReverseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	idemKey := c.GetHeader("Idempotency-Key")
	if idemKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Idempotency-Key required"})
		return
	}

	ref, err := h.service.Reverse(req.OriginalRef, idemKey)
	if err != nil {
		status := http.StatusInternalServerError
		msg := err.Error()
		if msg == "original transaction not found" || msg == "transaction already reversed" || msg == "insufficient funds" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reference": ref,
		"status":    "reversed",
	})
}

func (h *Handler) ReconcileWalletHandler(c *gin.Context) {
	walletIDStr := c.Param("wallet_id")
	walletID, err := strconv.ParseUint(walletIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid wallet ID"})
		return
	}

	ok, msg, err := h.service.ReconcileWallet(uint(walletID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reconciled": ok,
		"message":    msg,
	})
}
