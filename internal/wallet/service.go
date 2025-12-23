package wallet

import (
	"errors"
	"gorm.io/gorm"
)

type Service interface {
	GetWalletByUserID(userID uint) (*Wallet, error)
	GetBalance(tx *gorm.DB, walletID uint) (int64, error)
	Credit(tx *gorm.DB, walletID uint, amount int64) error
	Debit(tx *gorm.DB, walletID uint, amount int64) error
}

type walletService struct {
	repo Repository
	db   *gorm.DB
}

func NewWalletService(repo Repository, db *gorm.DB) Service {
	return &walletService{
		repo: repo,
		db:   db,
	}
}

func (ws *walletService) GetWalletByUserID(userID uint) (*Wallet, error) {
	return ws.repo.FindOrCreate(userID)
}

func (ws *walletService) GetBalance(tx *gorm.DB, walletID uint) (int64, error) {
	wallet, err := ws.repo.FindByID(tx, walletID)
	if err != nil {
		return 0, err
	}

	return wallet.Balance, nil
}

func (ws *walletService) Credit(tx *gorm.DB, walletID uint, amount int64) error {

	// Lock the wallet row
	wallet, err := ws.repo.LockWallet(tx, walletID)
	if err != nil {
		return err
	}

	// Update balance
	wallet.Balance += amount

	return ws.repo.UpdateBalance(tx, wallet)
}

func (ws *walletService) Debit(tx *gorm.DB, walletID uint, amount int64) error {

	// Lock wallet
	wallet, err := ws.repo.LockWallet(tx, walletID)
	if err != nil {
		return err
	}

	// Ensure sufficient balance
	if wallet.Balance < amount {
		return errors.New("insufficient funds")
	}

	wallet.Balance -= amount

	return ws.repo.UpdateBalance(tx, wallet)

}
