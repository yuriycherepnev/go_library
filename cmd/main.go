package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go-library/configs"
	"go-library/internal/composite"
	"go-library/internal/handlers"
	"go-library/pkg/logging"
)

func main() {
	cfg := config.GetConfig()
	log := logger.GetLogger()

	postgresComposite, err := composite.NewPostgresComposite(
		context.Background(),
		cfg.PostgresDB.Host,
		cfg.PostgresDB.Port,
		cfg.PostgresDB.User,
		cfg.PostgresDB.Password,
		cfg.PostgresDB.DBName,
	)
	if err != nil {
		log.Error.Printf("postgres composite failed: %v", err)
		return
	}

	router := echo.New()
	router.Use(middleware.Logger(), middleware.Recover())
	router.HTTPErrorHandler = func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		status := http.StatusInternalServerError
		message := http.StatusText(status)
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			status = httpErr.Code
			message = http.StatusText(status)
			if text, ok := httpErr.Message.(string); ok {
				message = text
			}
		}
		_ = handlers.WriteError(c, status, message)
	}

	authorComposite, err := composite.NewAuthorComposite(postgresComposite)
	if err != nil {
		log.Error.Printf("author composite failed: %v", err)
		return
	}
	authorComposite.Handler.Register(router)

	bookComposite, err := composite.NewBookComposite(postgresComposite)
	if err != nil {
		log.Error.Printf("book composite failed: %v", err)
		return
	}
	bookComposite.Handler.Register(router)

	readerComposite, err := composite.NewReaderComposite(postgresComposite)
	if err != nil {
		log.Error.Printf("reader composite failed: %v", err)
		return
	}
	readerComposite.Handler.Register(router)

	if err := router.Start(":8088"); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error.Printf("http server failed: %v", err)
	}
}
