// Команда bankd - точка входа банковского REST API (composition root).
// Здесь читается конфигурация, вручную собираются адаптеры и сервисы (без DI-фреймворка),
// монтируется маршрутизатор и запускается HTTP-сервер с graceful shutdown.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	appauth "go-n-go-bank/internal/adapter/auth"
	"go-n-go-bank/internal/adapter/cbr"
	appcrypto "go-n-go-bank/internal/adapter/crypto"
	"go-n-go-bank/internal/adapter/postgres"
	appsmtp "go-n-go-bank/internal/adapter/smtp"
	"go-n-go-bank/internal/core/port"
	"go-n-go-bank/internal/core/service"
	"go-n-go-bank/internal/platform/config"
	"go-n-go-bank/internal/platform/logger"
	"go-n-go-bank/internal/platform/scheduler"
	transporthttp "go-n-go-bank/internal/transport/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// Логгер ещё не собран - используем стандартный поток ошибок.
		os.Stderr.WriteString("конфигурация: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)

	// Контекст приложения завершается по SIGINT/SIGTERM (graceful shutdown).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Криптография карт: ключи обязательны, иначе падаем на старте (fail-fast).
	pubKey, err := os.ReadFile(cfg.PGPPublicKeyPath)
	if err != nil {
		log.Errorf("не прочитан публичный PGP-ключ %s: %v (сгенерируйте: make keys)", cfg.PGPPublicKeyPath, err)
		os.Exit(1)
	}
	privKey, err := os.ReadFile(cfg.PGPPrivateKeyPath)
	if err != nil {
		log.Errorf("не прочитан приватный PGP-ключ %s: %v (сгенерируйте: make keys)", cfg.PGPPrivateKeyPath, err)
		os.Exit(1)
	}
	cipher, err := appcrypto.NewCardCryptor(string(pubKey), string(privKey), cfg.PGPPassphrase, cfg.HMACSecret)
	if err != nil {
		log.Errorf("инициализация шифрования карт: %v", err)
		os.Exit(1)
	}

	// База данных: пул соединений + Ping.
	db, err := postgres.Open(ctx, cfg.DBDSN)
	if err != nil {
		log.Errorf("подключение к БД: %v", err)
		os.Exit(1)
	}
	defer db.Close()

	// Адаптеры-репозитории и инфраструктура.
	txManager := postgres.NewTxManager(db)
	userRepo := postgres.NewUserRepo(db)
	accountRepo := postgres.NewAccountRepo(db)
	cardRepo := postgres.NewCardRepo(db)
	txRepo := postgres.NewTransactionRepo(db)
	creditRepo := postgres.NewCreditRepo(db)
	analyticsRepo := postgres.NewAnalyticsRepo(db)

	hasher := appcrypto.NewBcryptHasher()
	jwtManager := appauth.NewJWTManager(cfg.JWTSecret, cfg.JWTTTL)
	rateProvider := cbr.New(0)

	// Mailer: при незаданном SMTP-хосте письма логируются (NoopMailer), а не роняют операции.
	var mailer port.Mailer
	if cfg.SMTPHost == "" {
		mailer = appsmtp.NewNoop(log)
		log.Warnf("SMTP_HOST не задан: email-уведомления будут логироваться как пропущенные")
	} else {
		mailer = appsmtp.New(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass)
	}

	// Сервисы (бизнес-логика) - зависят только от портов.
	authService := service.NewAuthService(userRepo, hasher, jwtManager, log)
	accountService := service.NewAccountService(accountRepo, txRepo, txManager, log)
	transferService := service.NewTransferService(accountRepo, txRepo, txManager, log)
	cardService := service.NewCardService(cardRepo, accountRepo, cipher, log)
	creditService := service.NewCreditService(creditRepo, accountRepo, txRepo, txManager, rateProvider, cfg.CBRMargin, cfg.CBRFallbackRate, log)
	analyticsService := service.NewAnalyticsService(analyticsRepo, accountRepo, log)

	// Шедулер списания кредитных платежей (каждые 12ч); горутина завершается по ctx.
	scheduler.New(creditRepo, accountRepo, txRepo, txManager, mailer, log, cfg.SchedulerInterval).Start(ctx)

	// Транспорт.
	handler := transporthttp.NewHandler(authService, accountService, transferService, cardService, creditService, analyticsService, log)
	authMW := transporthttp.NewAuthMiddleware(jwtManager, log)
	router := transporthttp.NewRouter(handler, authMW)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запуск сервера в фоне; ошибку отдаём в канал.
	serverErr := make(chan error, 1)
	go func() {
		log.Infof("HTTP-сервер слушает на :%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		log.Errorf("сбой сервера: %v", err)
		os.Exit(1)
	case <-ctx.Done():
		log.Infof("получен сигнал завершения, останавливаемся")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Errorf("graceful shutdown: %v", err)
	}
}
