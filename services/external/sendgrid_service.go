package external

import (
	"errors"
	"fmt"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/services/util"
)

type SendgridService struct {
	logger      logger.ILogger
	httpService util.IHttpService
	config      config.AppConfig
	client      *sendgrid.Client
}

type ISendgridService interface {
	SendEmail(to, subject, content string) error
	SendEmailWithTemplate(to, templateId string, params map[string]string) error
}

func NewSendgridService(logger logger.ILogger, httpService util.IHttpService, config config.AppConfig) ISendgridService {
	// Init SendGrid
	client := sendgrid.NewSendClient(config.SendgridConfig.ApiKey)
	return &SendgridService{
		logger:      logger,
		httpService: httpService,
		config:      config,
		client:      client,
	}
}

func (b SendgridService) SendEmail(to, subject, content string) error {
	from := mail.NewEmail(b.config.SendgridConfig.SenderName, b.config.SendgridConfig.SenderEmail)
	toEmail := mail.NewEmail("New User", to)

	email := mail.NewSingleEmail(from, subject, toEmail, "", fmt.Sprintf("<p>%s</p>", content))
	response, emailSendErr := b.client.Send(email)
	if emailSendErr != nil {
		b.logger.Error("Failed to send email: ", emailSendErr)
		return emailSendErr
	}
	if response.StatusCode == 200 || response.StatusCode == 201 || response.StatusCode == 202 {
		b.logger.Info("Email sent successfully")
	} else {
		b.logger.Error("Failed to send email", errors.New("unexpected response status code"))
		return errors.New("failed to send email, unexpected response status code")
	}
	return nil
}

func (b SendgridService) SendEmailWithTemplate(to, templateId string, params map[string]string) error {
	//TODO implement me
	panic("implement me")
}
