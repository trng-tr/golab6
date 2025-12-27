package services

import (
	"errors"
	"fmt"
	"net/mail"
)

func validateFields(fields ...string) error {
	for i, field := range fields {
		if field == "" {
			return fmt.Errorf("error: field  %d is empty", i)
		} else if len(field) <= 1 {
			return fmt.Errorf("error: field  %d is too short", i)
		}
	}
	return nil
}
func validateCustomerEmail(email string) (bool, error) {
	_, err := mail.ParseAddress(email)
	if err != nil {
		return false, errors.New("error: invalid email")
	}
	return true, nil
}
