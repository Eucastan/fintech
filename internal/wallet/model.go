package wallet

import "time"

type Wallet struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"uniqueIndex:idx_user_id"`
	Balance   int64  `gorm:"not null;default:0;index"`
	Currency  string `gorm:"size:10;default:'NGN';index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
