package handlers

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/queue"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
)

type UserEventHandler struct {
	authService            services.IAuthService
	emailService           services.IEmailService
	appLogger              logger.ILogger
	accountCreationHandler IAccountCreationHandler
}

func NewUserEventHandler(authService services.IAuthService, emailService services.IEmailService, appLogger logger.ILogger) queue.IEventHandler {
	// DI for User Event Handlers
	accountCreationHandler := NewAccountCreationHandler(constants.EVENT_USER_CREATED, emailService)
	return &UserEventHandler{
		authService:            authService,
		appLogger:              appLogger,
		accountCreationHandler: accountCreationHandler,
	}
}

func (e *UserEventHandler) HandleEvent(ctx context.Context, msg amqp.Delivery) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		resMessage := models.UserEvent{}
		if err := json.Unmarshal(msg.Body, &resMessage); err != nil {
			e.appLogger.Error("Failed to unmarshal message payload ", err)
			if rejectErr := msg.Reject(false); rejectErr != nil {
				e.appLogger.Error("Failed to reject invalid message", rejectErr)
			}
			return err
		}

		validationErr := resMessage.Validate()
		if validationErr != nil {
			e.appLogger.Error("Failed to validate message ", validationErr)
			return validationErr
		}

		userMap := map[string]interface{}{
			"email":        resMessage.User.Email,
			"eventType":    resMessage.EventType,
			"notification": resMessage.Notification,
		}

		switch resMessage.EventType {
		case constants.EVENT_USER_LOGIN:
			e.appLogger.Info("User login event received: ", userMap)
		case constants.EVENT_USER_CREATED:
			e.appLogger.Info("User created event received: ", userMap)
			err := e.accountCreationHandler.AccountCreationHandler(resMessage)
			if err != nil {
				return err
			}
		default:
			e.appLogger.Info("Unhandled event type received: ", userMap)
		}
		return nil
	}
}
