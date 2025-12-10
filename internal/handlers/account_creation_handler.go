package handlers

import (
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
)

type AccountCreationHandler struct {
	EventType    string
	User         models.UserEvent
	EmailService services.IEmailService
}

type IAccountCreationHandler interface {
	AccountCreationHandler(user models.UserEvent) error
}

func NewAccountCreationHandler(event string, emailService services.IEmailService) IAccountCreationHandler {
	return &AccountCreationHandler{
		EventType:    event,
		EmailService: emailService,
	}
}

func (a AccountCreationHandler) AccountCreationHandler(event models.UserEvent) error {
	sendEmailErr := a.EmailService.SendEmail(event.User.Email, 1, event.Notification)
	if sendEmailErr != nil {
		return sendEmailErr
	}
	return nil
}
