package user

import "gorm.io/gorm"

type Repository interface {
	CreateUser(u *User) error
	FindByID(id uint) (*User, error)
	FindByEmail(email string) (*User, error)
}

type UserRepo struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &UserRepo{db: db}
}

func (ur *UserRepo) CreateUser(u *User) error {
	return ur.db.Create(u).Error
}

func (ur *UserRepo) FindByID(id uint) (*User, error) {
	var u User
	if err := ur.db.First(&u, id).Error; err != nil {
		return nil, err
	}

	return &u, nil
}

func (ur *UserRepo) FindByEmail(email string) (*User, error) {
	var u User
	if err := ur.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}

	return &u, nil
}
