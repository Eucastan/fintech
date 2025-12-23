package server

import (
	"github.com/Eucastan/fintech/internal/config"
	"github.com/Eucastan/fintech/internal/database"
	"github.com/Eucastan/fintech/internal/ledger"
	"github.com/Eucastan/fintech/internal/middleware"
	"github.com/Eucastan/fintech/internal/transaction"
	"github.com/Eucastan/fintech/internal/user"
	"github.com/Eucastan/fintech/internal/wallet"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	db := database.Connect(cfg)
	// Auto-migrate
	db.AutoMigrate(&user.User{}, &wallet.Wallet{}, &ledger.LedgerEntry{}, &transaction.Transaction{})

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo, cfg)
	userHandler := user.NewHandler(userSvc)

	walletRepo := wallet.NewWalletRepository(db)
	walletSvc := wallet.NewWalletService(walletRepo, db)

	ledgerRepo := ledger.NewLedgerEntryRepository(db)
	ledgerSvc := ledger.NewLedgerEntryService(ledgerRepo)

	txRepo := transaction.NewTXRepository(db)
	txSvc := transaction.NewTXService(db, txRepo, walletSvc, ledgerSvc)
	txHandler := transaction.NewHandler(txSvc)

	r := gin.Default()
	r.POST("/register", userHandler.RegisterHandler)
	r.POST("/login", userHandler.LoginHandler)

	// Add auth
	auth := r.Group("")
	auth.Use(middleware.AuthMiddleware(cfg))
	auth.GET("/profile", userHandler.ProfileHandler)
	auth.POST("/transfer", txHandler.Transfer)

	// Admin routes
	admin := auth.Group("/admin")
	admin.Use(middleware.RequiredRole("admin"))
	admin.POST("/reverse", txHandler.ReverseHandler)
	admin.GET("/reconcile/wallet/:wallet_id", txHandler.ReconcileWalletHandler)

	r.Run(":" + cfg.PORT)
}
