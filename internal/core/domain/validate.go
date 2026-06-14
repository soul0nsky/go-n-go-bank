package domain

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// validate - единый экземпляр валидатора (потокобезопасен, кеширует правила структур).
var validate = validator.New(validator.WithRequiredStructEnabled())

// Validate проверяет произвольную структуру по тегам `validate:"..."` и возвращает
// доменную ошибку ErrValidation с человекочитаемым перечнем нарушенных полей.
func Validate(v any) error {
	err := validate.Struct(v)
	if err == nil {
		return nil
	}

	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		// например, передан не-структурный тип
		return fmt.Errorf("%w: %v", ErrValidation, err)
	}

	var b strings.Builder
	for _, fe := range verrs {
		if b.Len() > 0 {
			b.WriteString("; ")
		}
		fmt.Fprintf(&b, "поле %q не прошло правило %q", fe.Field(), fe.Tag())
	}
	return fmt.Errorf("%w: %s", ErrValidation, b.String())
}
