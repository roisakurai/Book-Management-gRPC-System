package service

import (
	"errors"
	"p3-gc02/internal/helper"
	model "p3-gc02/internal/models"
	repository "p3-gc02/internal/repositories"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthService struct {
	UserRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{
		UserRepo: userRepo,
	}
}

func (s *AuthService) Register(username string, password string) (string, error) {
	if username == "" || password == "" {
		return "", errors.New("username and password are required")
	}

	existingUser, err := s.UserRepo.FindByUsername(username)
	if err == nil && existingUser != nil {
		return "", errors.New("username already exists")
	}

	if err != nil && err != mongo.ErrNoDocuments {
		return "", err
	}

	hashedPassword, err := helper.HashPassword(password)
	if err != nil {
		return "", err
	}

	user := model.User{
		ID:       uuid.New().String(),
		Username: username,
		Password: hashedPassword,
	}

	err = s.UserRepo.Create(user)
	if err != nil {
		return "", err
	}

	token, err := helper.GenerateJWT(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) Login(username string, password string) (string, error) {
	if username == "" || password == "" {
		return "", errors.New("username and password are required")
	}

	user, err := s.UserRepo.FindByUsername(username)
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	isPasswordValid := helper.CheckPasswordHash(password, user.Password)
	if !isPasswordValid {
		return "", errors.New("invalid username or password")
	}

	token, err := helper.GenerateJWT(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}
