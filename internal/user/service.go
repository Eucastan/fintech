package user

import (
	"errors"
	"github.com/Eucastan/fintech/internal/config"
	"github.com/Eucastan/fintech/internal/utils"
	"github.com/Eucastan/fintech/pkg/jwt"
)

type Service struct {
	repo Repository
	cfg  *config.Config
}

func NewService(r Repository, cfg *config.Config) *Service {
	return &Service{
		repo: r,
		cfg:  cfg,
	}
}

func (s *Service) Register(u *User) error {
	hashed, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}

	u.Password = hashed
	return s.repo.CreateUser(u)
}

func (s *Service) Login(email, password string) (*User, string, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, "", err
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, "", errors.New("invalid email or password")
	}

	token, err := jwt.GenerateToken(user.ID, user.Role, s.cfg.JWTSecret)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *Service) GetProfile(id uint) (*User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return user, nil
}
