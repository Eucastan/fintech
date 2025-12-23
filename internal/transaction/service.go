package transaction

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Eucastan/fintech/internal/ledger"
	"github.com/Eucastan/fintech/internal/wallet"
)

type Service interface {
	Transfer(
		fromWalletID uint,
		toWalletID uint,
		amount int64,
		idemkey string,
	) (string, error)

	TransferFromUser(
		userID uint,
		toWalletID uint,
		amount int64,
		idemkey string,
	) (string, error)

	Reverse(originalRef string, idemKey string) (string, error)
	ReconcileWallet(walletID uint) (bool, string, error)
}

type transactionService struct {
	db        *gorm.DB
	repo      Repository
	walletSvc wallet.Service
	ledgerSvc ledger.Service
}

func NewTXService(
	db *gorm.DB,
	repo Repository,
	walletSvc wallet.Service,
	ledgerSvc ledger.Service,
) Service {
	return &transactionService{
		db:        db,
		repo:      repo,
		walletSvc: walletSvc,
		ledgerSvc: ledgerSvc,
	}
}

func (ts *transactionService) Transfer(
	fromWalletID uint,
	toWalletID uint,
	amount int64,
	idemKey string,
) (string, error) {
	// Prevent self-transfer
	if fromWalletID == toWalletID {
		return "", errors.New("cannot transfer to self")
	}

	// Check idempotency at transaction level
	existing, err := ts.repo.FindByIdempotencyKey(idemKey)
	if err == nil && existing != nil {
		if existing.Status == "success" {
			return existing.Reference, nil
		}

		if existing.Status == "failed" {
			return "", errors.New("previous transfer failed, please retry with new key")
		}
	}

	// Generate reference
	ref := uuid.New().String()

	// Wrap everything in a DB transaction
	err = ts.db.Transaction(func(tx *gorm.DB) error {
		// Create pending transaction record
		trx := &Transaction{
			Reference:      ref,
			FromWallet:     fromWalletID,
			ToWallet:       toWalletID,
			Amount:         amount,
			IdempotencyKey: idemKey,
			Type:           "transfer",
			Status:         "pending",
			CreatedAt:      time.Now(),
		}

		if err := ts.repo.Create(tx, trx); err != nil {
			return err
		}

		// Debit sender wallet
		if err := ts.walletSvc.Debit(tx, fromWalletID, amount); err != nil {
			return err
		}

		// Credit receiver wallet
		if err := ts.walletSvc.Credit(tx, toWalletID, amount); err != nil {
			return err
		}

		// Reload wallets for accurate balances (post-update)
		fromWallet, err := ts.walletSvc.GetBalance(tx, fromWalletID)
		if err != nil {
			return err
		}

		toWallet, err := ts.walletSvc.GetBalance(tx, toWalletID)
		if err != nil {
			return err
		}

		// Ledger double-entry
		if err := ts.ledgerSvc.RecordTransfer(
			tx,
			fromWalletID,
			toWalletID,
			amount,
			ref,
			fromWallet,
			toWallet,
		); err != nil {
			return err
		}

		// Mark transaction SUCCESS
		return ts.repo.UpdateStatus(tx, ref, "success")

	})

	if err != nil {
		return "", err
	}

	return ref, nil
}

func (ts *transactionService) TransferFromUser(
	userID uint,
	toWalletID uint,
	amount int64,
	idemKey string,
) (string, error) {
	fromWallet, err := ts.walletSvc.GetWalletByUserID(userID)
	if err != nil {
		return "", err
	}

	return ts.Transfer(fromWallet.ID, toWalletID, amount, idemKey)
}

func (ts *transactionService) Reverse(originalRef string, idemKey string) (string, error) {
	original, err := ts.repo.FindByReference(originalRef)
	if err != nil {
		return "", errors.New("original transaction not found")
	}

	if original.IsReversed {
		return "", errors.New("transaction already reversed")
	}

	if original.Status != "success" {
		return "", errors.New("only successful transactions can be reversed")
	}

	// Swap from/to for reversal
	fromWalletID := original.ToWallet
	toWalletID := original.FromWallet
	amount := original.Amount

	existing, err := ts.repo.FindByIdempotencyKey(idemKey)
	if err == nil && existing != nil {
		if existing.Status == "success" {
			return existing.Reference, nil
		}

		if existing.Status == "failed" {
			return "", errors.New("previous reversal failed, retry with new key")
		}
	}

	ref := uuid.New().String()

	err = ts.db.Transaction(func(tx *gorm.DB) error {
		// Creating pending reversal
		trx := &Transaction{
			Reference:         ref,
			FromWallet:        fromWalletID,
			ToWallet:          toWalletID,
			Amount:            amount,
			IdempotencyKey:    idemKey,
			Type:              "reversal",
			Status:            "pending",
			ReversalReference: originalRef,
			CreatedAt:         time.Now(),
		}
		if err := ts.repo.Create(tx, trx); err != nil {
			return err
		}

		// Debit original receiver (now sender)
		if err := ts.walletSvc.Debit(tx, fromWalletID, amount); err != nil {
			return err
		}

		// Credit original sender (now receiver)
		if err := ts.walletSvc.Credit(tx, fromWalletID, amount); err != nil {
			return err
		}

		// Get post-reversal balances
		fromBalance, err := ts.walletSvc.GetBalance(tx, fromWalletID)
		if err != nil {
			return err
		}
		toBalance, err := ts.walletSvc.GetBalance(tx, toWalletID)
		if err != nil {
			return err
		}

		// Record on Ledger as reversal
		if err := ts.ledgerSvc.RecordTransfer(
			tx,
			fromWalletID,
			toWalletID,
			amount,
			ref,
			fromBalance,
			toBalance,
		); err != nil {
			return err
		}

		// Mark original as reversed
		if err := ts.repo.MarkAsReversed(tx, originalRef); err != nil {
			return err
		}

		// Success
		return ts.repo.UpdateStatus(tx, ref, "success")
	})

	if err != nil {
		return "", err
	}
	return ref, nil
}

func (ts *transactionService) ReconcileWallet(walletID uint) (bool, string, error) {
	// Get wallet balance
	walletBalance, err := ts.walletSvc.GetBalance(ts.db, walletID)
	if err != nil {
		return false, "", err
	}

	// Compute sum from ledger (all credits - all debits)
	var ledgerSum int64
	err = ts.db.Model(&ledger.LedgerEntry{}).Select("SUM(amount)").Where("wallet_id = ?", walletID).Scan(&ledgerSum).Error
	if err != nil {
		return false, "", err
	}

	// Compare for reconciliation feedback
	if walletBalance != ledgerSum {
		return false, "Discrepancy: Not balanced", nil
	}

	return true, "Reconciliation successful", nil
}
