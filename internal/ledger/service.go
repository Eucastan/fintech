package ledger

import (
	"time"

	"gorm.io/gorm"
)

type Service interface {
	RecordTransfer(
		tx *gorm.DB,
		fromwalletID uint,
		towalletID uint,
		amount int64,
		Reference string,
		fromBalanceAfter int64,
		toBalanceAfter int64,
	) error
}

type ledgerEntryService struct {
	repo Repository
}

func NewLedgerEntryService(repo Repository) Service {
	return &ledgerEntryService{
		repo: repo,
	}
}

func (l *ledgerEntryService) RecordTransfer(
	tx *gorm.DB,
	fromwalletID uint,
	towalletID uint,
	amount int64,
	reference string,
	fromBalanceAfter int64,
	toBalanceAfter int64,
) error {

	// Debit sender
	debit := &LedgerEntry{
		WalletID:     fromwalletID,
		Amount:       amount,
		EntryType:    "debit",
		Reference:    reference,
		BalanceAfter: fromBalanceAfter,
		CreatedAt:    time.Now(),
	}

	if err := l.repo.CreateLedgerEntry(tx, debit); err != nil {
		return err
	}

	// Credit receiver
	credit := &LedgerEntry{
		WalletID:     towalletID,
		Amount:       amount,
		EntryType:    "credit",
		Reference:    reference,
		BalanceAfter: toBalanceAfter,
		CreatedAt:    time.Now(),
	}

	if err := l.repo.CreateLedgerEntry(tx, credit); err != nil {
		return err
	}

	return nil
}
