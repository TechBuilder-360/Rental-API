package brevo

import (
	"context"
	"errors"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/apm"
	"github.com/TechBuilder-360/Rental-API/pkg/domain/email"
	"github.com/TechBuilder-360/Rental-API/pkg/log"
)

type MailPayload struct {
	HTMLContent string       `json:"htmlContent"`
	Sender      Sender       `json:"sender"`
	Subject     string       `json:"subject"`
	To          []Sender     `json:"to"`
	Attachment  []Attachment `json:"attachment,omitempty"`
}

type Attachment struct {
	Content string `json:"content"`
	Name    string `json:"name"`
}

type Sender struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Success struct {
	MessageID string `json:"messageId"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (b *brevo) Send(ctx context.Context, payload email.Message) error {
	// logger := log.LoggerInContext(ctx).WithField("provider", b.DisplayName())
	errorResponse := &ErrorResponse{}
	to := []Sender{}

	to = append(to, Sender{
		Email: payload.To,
	})

	var attachments []Attachment
	for _, att := range payload.Attachments {
		attachments = append(attachments, Attachment{
			Content: string(att.Content),
			Name:    att.Name,
		})
	}

	request := &MailPayload{
		HTMLContent: payload.HTMLBody,
		To:          to,
		Subject:     payload.Subject,
		Attachment:  attachments,
		Sender: Sender{
			Email: "tech.builder.circle@gmail.com",
			Name:  config.Instance.AppName,
		},
	}

	resp, err := apm.HTTPClient().R().
		SetContext(ctx).
		SetHeader("api-key", b.config.ApiKey).
		SetHeader("Content-Type", "application/json").
		SetBody(request).
		SetError(errorResponse).
		Post(b.config.BaseURL + "/v3/smtp/email")

	if err != nil {
		log.WithError(err).Error("failed to send email via Brevo")
		return err
	}

	if resp.IsError() {
		log.Error("failed to send email via Brevo: %v", errorResponse)
		return errors.New(errorResponse.Message)
	}
	return nil
}
