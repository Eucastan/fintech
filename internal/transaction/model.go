package transaction

import "time"

type Transaction struct {
	ID                uint   `gorm:"primaryKey"`
	Reference         string `gorm:"uniqueIndex;size:64"`
	FromWallet        uint
	ToWallet          uint
	Amount            int64
	IdempotencyKey    string `gorm:"uniqueIndex;size:128"`
	Type              string `gorm:"size:20"` // transfer, credit, debit
	Status            string `gorm:"size:20"` // pending, success, failed
	ReversalReference string `gorm:"size:64;index"`
	IsReversed        bool   `gorm:"default:false"`
	CreatedAt         time.Time
}
