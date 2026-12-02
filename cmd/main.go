package main

import (
	"context"
	"github.com/julienschmidt/httprouter"
	"go-library/configs"
	"go-library/internal/composite"
	"go-library/pkg/logging"
	"net/http"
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
		cfg.PostgresDB.DBName)

	if err != nil {
		log.Error.Printf("postgres composite failed: %v", err)
		return
	}

	router := httprouter.New()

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

	err = http.ListenAndServe(":8088", router)
	if err != nil {
		return
	}
}
