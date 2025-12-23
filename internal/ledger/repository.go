package ledger

import (
	"gorm.io/gorm"
)

type Repository interface {
	CreateLedgerEntry(tx *gorm.DB, entry *LedgerEntry) error
}

type LedgerEntryRepo struct {
	db *gorm.DB
}

func NewLedgerEntryRepository(db *gorm.DB) Repository {
	return &LedgerEntryRepo{db: db}
}

func (l *LedgerEntryRepo) CreateLedgerEntry(tx *gorm.DB, entry *LedgerEntry) error {
	return tx.Create(entry).Error
}
