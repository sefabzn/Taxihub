package utils

import (
	"github.com/go-playground/validator/v10"
)

type CustomValidator struct {
	Validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.Validator.Struct(i); err != nil {
		return err
	}
	return nil
}

// NewValidator creates a new instance of CustomValidator
func NewValidator() *CustomValidator {
	return &CustomValidator{
		Validator: validator.New(),
	}
}
