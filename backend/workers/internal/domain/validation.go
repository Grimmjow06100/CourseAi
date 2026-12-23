package domain

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrBlankField        = errors.New("required field is blank")
	ErrInvalidCollection = errors.New("collection contains invalid values")
	ErrInvalidOrder      = errors.New("order must be greater than 0")
	ErrNewUUIDCreation   = errors.New("une erreur est survenue dans la creation de l'UUID")
)

func RequireNotBlank(fieldName string, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s", ErrBlankField, fieldName)
	}
	return nil
}

func ValidatePositiveInt(fieldName string, value int) error {
	if value <= 0 {
		return fmt.Errorf("%w: %s", ErrInvalidOrder, fieldName)
	}
	return nil
}
