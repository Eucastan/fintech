package transaction

import "gorm.io/gorm"

type Repository interface {
	Create(tx *gorm.DB, t *Transaction) error
	FindByIdempotencyKey(key string) (*Transaction, error)
	UpdateStatus(tx *gorm.DB, ref, status string) error
	FindByReference(ref string) (*Transaction, error)
	MarkAsReversed(tx *gorm.DB, ref string) error
}

type transactionRepo struct {
	db *gorm.DB
}

func NewTXRepository(db *gorm.DB) Repository {
	return &transactionRepo{db: db}
}

func (tr *transactionRepo) Create(tx *gorm.DB, t *Transaction) error {
	return tx.Create(t).Error
}

func (tr *transactionRepo) FindByIdempotencyKey(key string) (*Transaction, error) {
	var t Transaction

	err := tr.db.Where("idempotency_key = ?", key).First(&t).Error
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (tr *transactionRepo) UpdateStatus(tx *gorm.DB, ref, status string) error {
	return tx.Model(&Transaction{}).Where("reference = ?", ref).Update("status", status).Error
}

func (tr *transactionRepo) FindByReference(ref string) (*Transaction, error) {
	var t Transaction
	err := tr.db.Where("reference = ?", ref).First(&t).Error
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (tr *transactionRepo) MarkAsReversed(tx *gorm.DB, ref string) error {
	return tx.Model(&Transaction{}).Where("reference = ?", ref).Update("is_reversed", true).Error
}
