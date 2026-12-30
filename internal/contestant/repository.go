package contestant

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ContestantPostgresGateway struct {
	pool *pgxpool.Pool
}

func NewContestantPostgresGateway(pool *pgxpool.Pool) *ContestantPostgresGateway {
	return &ContestantPostgresGateway{pool}
}

func (c *ContestantPostgresGateway) Create(ctx context.Context, co *Contestant) error {
	sql := `
		INSERT INTO contestant (handle, email, password, name, country, university, city)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := c.pool.Exec(ctx, sql, co.Handle, co.Email, co.Password, co.Name, co.Country, co.University, co.City)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return HandleOrEmailAlreadyTaken
	}
	return err
}

var (
	HandleOrEmailAlreadyTaken = errors.New("The contestant handle or email is already taken!")
)
