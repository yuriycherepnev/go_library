package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func (c Config) DSN() string {
	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, c.Port),
		Path:   "/" + c.DBName,
	}).String()
}

func NewClient(ctx context.Context, host, port, user, password, dbName string) (*sql.DB, error) {
	config := Config{Host: host, Port: port, User: user, Password: password, DBName: dbName}
	pgxConfig, err := pgx.ParseConfig(config.DSN())
	if err != nil {
		return nil, fmt.Errorf("invalid PostgreSQL connection config: %w", err)
	}
	db := stdlib.OpenDB(*pgxConfig)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}
	log.Println("PostgreSQL client initialized successfully")
	return db, nil
}
