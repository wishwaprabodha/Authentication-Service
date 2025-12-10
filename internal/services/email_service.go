package services

import (
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	externalServices "github.com/wishwaprabodha/AuthenticationService/services/external"
)

type EmailService struct {
	config          config.AppConfig
	logger          logger.ILogger
	sendgridService externalServices.ISendgridService
}

type IEmailService interface {
	SendEmail(email string, notificationActivityId int, notificationVariables models.Notification) error
}

func NewEmailService(config config.AppConfig, logger logger.ILogger, sendgridService externalServices.ISendgridService) IEmailService {
	return &EmailService{
		config:          config,
		logger:          logger,
		sendgridService: sendgridService,
	}
}

func (e *EmailService) SendEmail(email string, notificationActivityId int, notification models.Notification) error {
	sendEmailErr := e.sendgridService.SendEmail(email, notification.Subject, notification.Content)
	if sendEmailErr != nil {
		e.logger.Error("Failed to send email", sendEmailErr)
		return sendEmailErr
	}
	return nil
}
