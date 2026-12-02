package composite

import (
	"context"
	"database/sql"
	"fmt"
	"go-library/pkg/client/postgres"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresComposite struct {
	db     *sql.DB
	gormDB *gorm.DB
}

func NewPostgresComposite(ctx context.Context, Host, Port, User, Password, DBName string) (*PostgresComposite, error) {
	client, err := postgres.NewClient(ctx, Host, Port, User, Password, DBName)

	if err != nil {
		return nil, err
	}
	gormDB, err := gorm.Open(gormpostgres.New(gormpostgres.Config{Conn: client}), &gorm.Config{})
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("initialize GORM: %w", err)
	}

	return &PostgresComposite{
		db:     client,
		gormDB: gormDB,
	}, nil
}
