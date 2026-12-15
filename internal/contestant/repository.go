package contestant

import "github.com/jackc/pgx/v5"

type ContestantPgGateway struct {
	client *pgx.Conn
}

func NewContestantPgGateway(client *pgx.Conn) *ContestantPgGateway {
	return &ContestantPgGateway{
		client: client,
	}
}

func Create() {

}
