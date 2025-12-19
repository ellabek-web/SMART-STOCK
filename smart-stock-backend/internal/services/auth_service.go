package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/eliasbek/smart-stock-backend/internal/config"
	"github.com/eliasbek/smart-stock-backend/internal/models"
	"github.com/eliasbek/smart-stock-backend/internal/repositories"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repositories.UserRepository
}

func NewAuthService(userRepo *repositories.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(email, password, confirmPassword string) error {
	if password != confirmPassword {
		return errors.New("passwords do not match")
	}
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &models.User{Email: email, Password: string(hashedPass)}
	return s.userRepo.CreateUser(user)
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.userRepo.FindUserByEmail(email)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString([]byte(config.AppConfig.JWTSecret))
}

func (s *AuthService) ForgotPassword(email string) (string, error) {
	user, err := s.userRepo.FindUserByEmail(email)
	if err != nil {
		return "", err
	}
	// Generate reset token
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	tokenStr := hex.EncodeToString(buf)
	resetToken := &models.PasswordResetToken{
		UserID: user.ID,
		Token:  tokenStr,
		Expiry: time.Now().Add(time.Hour * 1), // 1 hour expiry
	}
	if err := s.userRepo.CreateResetToken(resetToken); err != nil {
		return "", err
	}
	return tokenStr, nil // Return token to send in email
}

func (s *AuthService) ResetPassword(tokenStr, newPass, confirmPass string) error {
	if newPass != confirmPass {
		return errors.New("passwords do not match")
	}
	resetToken, err := s.userRepo.FindResetToken(tokenStr)
if err != nil {
	return err
}

user, err := s.userRepo.FindUserByID(resetToken.UserID)
if err != nil {
	return err
}
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPass)
	if err := s.userRepo.UpdateUser(user); err != nil {
		return err
	}
	return s.userRepo.DeleteResetToken(resetToken)
}