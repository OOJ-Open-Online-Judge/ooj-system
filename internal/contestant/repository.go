package contestant

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ContestantRepository struct {
	pool *pgxpool.Pool
}

func NewContestantPgGateway(pool *pgxpool.Pool) *ContestantRepository {
	return &ContestantRepository{
		pool: pool,
	}
}

func (c *ContestantRepository) Create(ctx context.Context, co *Contestant) error {
	if err := co.Validate(); err != nil {
		return err
	}
	sql := `
		INSERT INTO contestant (handle, email, password, name, country, university, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := c.pool.Exec(ctx, sql, co.Handle, co.Email, co.Password, co.Name, co.Country, co.University, co.City)
	return err
}
