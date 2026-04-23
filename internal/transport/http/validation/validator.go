package validation

import (
	"reflect"

	"github.com/go-playground/validator"
)

var Validator = NewValidator()

func NewValidator() *validator.Validate {
	validate := validator.New()

	validate.RegisterValidation("monthyear", func(fl validator.FieldLevel) bool {
		value, ok := monthYearString(fl.Field())
		if !ok || value == "" {
			return true
		}

		_, err := ParseMonthYear(value)
		return err == nil
	})

	validate.RegisterValidation("monthyearltefield", func(fl validator.FieldLevel) bool {
		left, ok := monthYearString(fl.Field())
		if !ok || left == "" {
			return true
		}

		rightField := fl.Parent().FieldByName(fl.Param())
		right, ok := monthYearString(rightField)
		if !ok || right == "" {
			return true
		}

		leftTime, err := ParseMonthYear(left)
		if err != nil {
			return true
		}

		rightTime, err := ParseMonthYear(right)
		if err != nil {
			return true
		}

		return !leftTime.After(rightTime)
	})

	return validate
}

func monthYearString(field reflect.Value) (string, bool) {
	if !field.IsValid() {
		return "", false
	}

	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return "", true
		}
		field = field.Elem()
	}

	if field.Kind() != reflect.String {
		return "", false
	}

	return field.String(), true
}
