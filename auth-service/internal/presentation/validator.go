package presentation

import validator_driver "github.com/go-playground/validator/v10"

var validator *validator_driver.Validate

func init() {
	validator = validator_driver.New(validator_driver.WithRequiredStructEnabled())
}

func Validate(i any) error {
	return validator.Struct(i)
}
