package services

import (
	"errors"
	"fmt"
	"net/mail"

	"github.com/trng-tr/golab6/internal2/domain"
)

func validateStringFields(fields ...string) error {
	for i, field := range fields {
		if field == "" {
			return fmt.Errorf("error: field  %d is empty", i)
		} else if len(field) <= 1 {
			return fmt.Errorf("error: field  %d is too short", i)
		}
	}
	return nil
}

func validateNumberFields(fields ...float64) error {
	for i, field := range fields {
		if field <= 0 {
			return fmt.Errorf("error: value of field %d is invalid", i)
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
func validateCurrency(currency string) error {
	if currency == "" {
		return errors.New("error: invalid currency")
	}
	if currency != domain.Dollar && currency != domain.Euro {
		return errors.New("error: unknown currency")
	}
	return nil
}
