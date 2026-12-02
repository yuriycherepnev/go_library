package composite

import (
	"context"
	"database/sql"
	"go-library/pkg/client/postgres"
)

type PostgresComposite struct {
	db *sql.DB
}

func NewPostgresComposite(ctx context.Context, Host, Port, User, Password, DBName string) (*PostgresComposite, error) {
	client, err := postgres.NewClient(ctx, Host, Port, User, Password, DBName)

	if err != nil {
		return nil, err
	}

	return &PostgresComposite{
		db: client,
	}, nil
}
