package business

import "simora/internal/business/adapter/psql"

type Repository struct {
	conn *psql.PsqlDB
}

func New(conn *psql.PsqlDB) *Repository {
	return &Repository{
		conn: conn,
	}
}
