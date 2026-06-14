// Package service содержит бизнес-логику банка. Сервисы зависят только от портов
// (core/port), не от конкретных адаптеров - это и есть "чистая архитектура" из ТЗ.
package service

import (
	"context"
	"errors"
	"fmt"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

// minPasswordLen - минимальная длина пароля при регистрации.
const minPasswordLen = 8

// AuthService реализует регистрацию и аутентификацию пользователей.
type AuthService struct {
	users  port.UserRepository
	hasher port.PasswordHasher
	tokens port.TokenIssuer
	log    port.Logger
}

func NewAuthService(users port.UserRepository, hasher port.PasswordHasher, tokens port.TokenIssuer, log port.Logger) *AuthService {
	return &AuthService{users: users, hasher: hasher, tokens: tokens, log: log}
}

// уникальность email/username гарантируется ограничениями БД (ошибка маппится в домен).
func (s *AuthService) Register(ctx context.Context, email, username, password string) (domain.User, error) {
	candidate := domain.User{Email: email, Username: username}
	if err := domain.Validate(candidate); err != nil {
		return domain.User{}, err
	}
	if len(password) < minPasswordLen {
		return domain.User{}, fmt.Errorf("%w: пароль должен быть не короче %d символов", domain.ErrValidation, minPasswordLen)
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("хеширование пароля: %w", err)
	}

	user, err := s.users.Create(ctx, email, username, hash)
	if err != nil {
		return domain.User{}, err
	}
	s.log.WithField("user_id", user.ID).Infof("зарегистрирован пользователь %s", user.Username)
	return user, nil
}

// Login проверяет пару email+пароль и выдаёт JWT на 24 часа.
// На любое расхождение возвращает единый ErrInvalidCredentials (не раскрываем, что именно неверно).
func (s *AuthService) Login(ctx context.Context, email, password string) (token string, user domain.User, err error) {
	user, err = s.users.ByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.User{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return "", domain.User{}, err
	}
	if err := s.hasher.Compare(user.PasswordHash, password); err != nil {
		return "", domain.User{}, domain.ErrInvalidCredentials
	}

	token, err = s.tokens.Issue(user.ID)
	if err != nil {
		return "", domain.User{}, fmt.Errorf("выпуск токена: %w", err)
	}
	s.log.WithField("user_id", user.ID).Infof("вход выполнен")
	return token, user, nil
}
