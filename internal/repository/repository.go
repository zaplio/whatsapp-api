package repository

import (
	"context"
	"whatsapp-api/internal/provider"
	entity "whatsapp-api/model/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository interface {
	FindByAccountID(ctx context.Context, id string) (*entity.Account, error)
}

type repo struct {
	logger provider.ILogger
	pool   *pgxpool.Pool
}

func NewPostgresRepository(logger provider.ILogger, pool *pgxpool.Pool) PostgresRepository {
	return &repo{
		logger: logger,
		pool:   pool,
	}
}
