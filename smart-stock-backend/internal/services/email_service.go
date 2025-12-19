package services

import (
	"fmt"

	"github.com/eliasbek/smart-stock-backend/internal/config"

	"github.com/go-mail/mail"
)

func SendResetEmail(toEmail, token string) error {
	resetURL := fmt.Sprintf("%s/reset?token=%s", config.AppConfig.AppURL, token) // Frontend reset page
	m := mail.NewMessage()
	m.SetBody("text/plain", fmt.Sprintf("Click to reset password: %s", resetURL))
	m.SetHeader("From", config.AppConfig.SMTPUser)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Password Reset for Smart Stock")

	d := mail.NewDialer(config.AppConfig.SMTPHost, 587, config.AppConfig.SMTPUser, config.AppConfig.SMTPPass)
	return d.DialAndSend(m)
}