package models

import (
	"errors"
	"reflect"
)

type UserEvent struct {
	EventType    string       `json:"event_type"`
	User         User         `json:"user"`
	Notification Notification `json:"notification"`
}

type Notification struct {
	Subject string `json:"subject"`
	Content string `json:"content"`
	Type    string `json:"type"`
}

func (e *UserEvent) Validate() error {
	if e.EventType == "" {
		err := errors.New("event_type is required")
		return err
	}
	// Assuming User is a struct, check if it's empty
	if reflect.DeepEqual(e.User, User{}) {
		err := errors.New("user details are required")
		return err
	}
	return nil
}
