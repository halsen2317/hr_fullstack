package service

import (
	"errors"

	"logic-grpc-service/config"
	"logic-grpc-service/internal/auth"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{userRepo: repository.NewUserRepository()}
}

func (s *AuthService) Register(username, password string, role int32) (int64, error) {
	if username == "" || password == "" {
		return 0, errors.New("username and password required")
	}
	if role != 1 && role != 2 {
		return 0, errors.New("invalid role")
	}

	_, err := s.userRepo.FindByUsername(username)
	if err == nil {
		return 0, errors.New("username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	user := &model.User{
		Username: username,
		Password: string(hashed),
		Role:     role,
	}
	if err := s.userRepo.Create(user); err != nil {
		return 0, err
	}
	return user.ID, nil
}

func (s *AuthService) Login(username, password string) (string, int64, int32, error) {
	if username == "" || password == "" {
		return "", 0, 0, errors.New("username and password required")
	}

	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", 0, 0, errors.New("invalid username or password")
		}
		return "", 0, 0, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", 0, 0, errors.New("invalid username or password")
	}

	token, err := auth.GenerateToken(config.AppConfig.JWT.Secret, user.ID, user.Role)
	if err != nil {
		return "", 0, 0, err
	}
	return token, user.ID, user.Role, nil
}
