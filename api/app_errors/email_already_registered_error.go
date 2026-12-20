package app_errors

import (
	"fmt"
)

// EmailAlreadyRegisteredError is returned when registering with an email that
// already belongs to another user.
type EmailAlreadyRegisteredError struct {
	email string
}

func NewEmailAlreadyRegisteredError(email string) error {
	return EmailAlreadyRegisteredError{email}
}

func (e EmailAlreadyRegisteredError) Error() string {
	return fmt.Sprintf("email %s is already registered", e.email)
}
