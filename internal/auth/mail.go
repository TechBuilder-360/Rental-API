package auth

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"math"
	"time"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/internal/database"
	"github.com/TechBuilder-360/Rental-API/pkg/constant"
	emailDomain "github.com/TechBuilder-360/Rental-API/pkg/domain/email"
	"github.com/TechBuilder-360/Rental-API/pkg/log"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
	"github.com/TechBuilder-360/Rental-API/statics"
)

const (
	otpTemplatePath  = "email_templates/otp.html"
	defaultOTPExpiry = 5 * time.Minute
	defaultAppName   = "Rental API"
)

var otpEmailTemplate = template.Must(
	template.ParseFS(statics.EmailTemplates, otpTemplatePath),
)

type otpEmailTemplateData struct {
	AppName    string
	OTP        string
	ExpiryText string
	Year       int
}

func getEmailServiceProvider(ctx context.Context) (emailDomain.Email, error) {
	return provider.LocateImpl[emailDomain.Email](ctx, database.DBInstance(), constant.ServiceEmailProvider)
}

func buildOTPEmailMessage(recipientEmail, otp string, ttl time.Duration) (emailDomain.Message, error) {
	if ttl <= 0 {
		ttl = defaultOTPExpiry
		if config.Instance != nil && config.Instance.OTPTTLs > 0 {
			ttl = time.Duration(config.Instance.OTPTTLs) * time.Minute
		}
	}

	appName := defaultAppName
	if config.Instance != nil && config.Instance.AppName != "" {
		appName = config.Instance.AppName
	}

	expiryText := formatOTPExpiry(ttl)
	data := otpEmailTemplateData{
		AppName:    appName,
		OTP:        otp,
		ExpiryText: expiryText,
		Year:       time.Now().Year(),
	}

	var htmlBuf bytes.Buffer
	if err := otpEmailTemplate.Execute(&htmlBuf, data); err != nil {
		return emailDomain.Message{}, fmt.Errorf("execute otp email template: %w", err)
	}

	textBody := fmt.Sprintf(
		"Your %s verification code is: %s\n\nThis code expires in %s. Never share this code with anyone.\nIf you didn't request this code, you can safely ignore this email.",
		appName,
		otp,
		expiryText,
	)

	return emailDomain.Message{
		To:       recipientEmail,
		Subject:  fmt.Sprintf("Your %s verification code", appName),
		HTMLBody: htmlBuf.String(),
		TextBody: textBody,
		Tag:      "otp",
	}, nil
}

func formatOTPExpiry(ttl time.Duration) string {
	minutes := int(math.Ceil(ttl.Minutes()))
	if minutes <= 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", minutes)
}

func sendOTPMail(ctx context.Context, recipientEmail string, otp string, ttl ...time.Duration) error {
	// create mailer service connection
	emailServiceProvider, err := getEmailServiceProvider(ctx)
	if err != nil {
		log.WithError(err).Error("failed to locate email service provider")
		return fmt.Errorf("locate email service provider: %w", err)
	}

	var expiry time.Duration
	if len(ttl) > 0 {
		expiry = ttl[0]
	}

	msg, err := buildOTPEmailMessage(recipientEmail, otp, expiry)
	if err != nil {
		log.WithError(err).Error("failed to build OTP email message")
		return err
	}

	if err := emailServiceProvider.Send(ctx, msg); err != nil {
		log.WithError(err).WithField("email", recipientEmail).Error("failed to send OTP email")
		return fmt.Errorf("send otp email: %w", err)
	}

	return nil
}
