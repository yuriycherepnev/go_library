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
		log.Error.Println("postgres composite failed")
	}

	router := httprouter.New()

	authorComposite, err := composite.NewAuthorComposite(postgresComposite)
	if err != nil {
		log.Error.Println("author composite failed")
	}
	authorComposite.Handler.Register(router)

	bookComposite, err := composite.NewBookComposite(postgresComposite)
	if err != nil {
		log.Error.Println("author composite failed")
	}
	bookComposite.Handler.Register(router)

	readerComposite, err := composite.NewReaderComposite(postgresComposite)
	if err != nil {
		log.Error.Println("reader composite failed")
	}
	readerComposite.Handler.Register(router)

	err = http.ListenAndServe(":8088", router)
	if err != nil {
		return
	}
}
