package ledger

import "time"

type LedgerEntry struct {
	ID           uint `gorm:"primaryKey"`
	WalletID     uint `gorm:"index"`
	Amount       int64
	EntryType    string `gorm:"size:10;index"`
	Reference    string `gorm:"index;size:64"`
	BalanceAfter int64
	CreatedAt    time.Time `gorm:"index"`
}
