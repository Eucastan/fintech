package wallet

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	LockWallet(tx *gorm.DB, id uint) (*Wallet, error)
	FindByID(tx *gorm.DB, id uint) (*Wallet, error)
	UpdateBalance(tx *gorm.DB, w *Wallet) error
	FindOrCreate(userID uint) (*Wallet, error)
}

type walletRepo struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) Repository {
	return &walletRepo{db: db}
}

func (r *walletRepo) LockWallet(tx *gorm.DB, walletID uint) (*Wallet, error) {
	var w Wallet
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", walletID).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *walletRepo) FindByID(tx *gorm.DB, walletID uint) (*Wallet, error) {
	var w Wallet
	if err := tx.Where("id = ?", walletID).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *walletRepo) UpdateBalance(tx *gorm.DB, w *Wallet) error {
	return tx.Model(w).Update("balance", w.Balance).Error
}

func (r *walletRepo) FindOrCreate(userID uint) (*Wallet, error) {
	var wallet Wallet
	err := r.db.Where("user_id = ?", userID).First(&wallet).Error
	if err == gorm.ErrRecordNotFound {
		wallet = Wallet{
			UserID:  userID,
			Balance: 0,
		}
		if err := r.db.Create(&wallet).Error; err != nil {
			return nil, err
		}
		return &wallet, nil
	}
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}
