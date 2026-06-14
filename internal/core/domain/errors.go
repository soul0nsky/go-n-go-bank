package domain

import "errors"

// Доменные ошибки-значения. Сервисы возвращают их, транспорт сопоставляет с HTTP-кодами
// через errors.Is. Так бизнес-логика не знает про HTTP, а транспорт - про детали БД.
var (
	ErrNotFound           = errors.New("ресурс не найден")
	ErrEmailTaken         = errors.New("email уже занят")
	ErrUsernameTaken      = errors.New("username уже занят")
	ErrInvalidCredentials = errors.New("неверный email или пароль")
	ErrForbidden          = errors.New("нет прав на этот ресурс")
	ErrInsufficientFunds  = errors.New("недостаточно средств")
	ErrInvalidAmount      = errors.New("сумма должна быть положительной")
	ErrSameAccount        = errors.New("счёт отправителя и получателя совпадают")
	ErrValidation         = errors.New("ошибка валидации")
	ErrInvalidTerm        = errors.New("срок кредита должен быть от 1 до 360 месяцев")
	ErrPredictRange       = errors.New("период прогноза должен быть от 1 до 365 дней")
)
