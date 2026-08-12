package rolepermission

import "simora/internal/user/repository/psql"

type Repository struct {
	conn *psql.PsqlDB
}

func New(conn *psql.PsqlDB) *Repository {
	return &Repository{
		conn: conn,
	}
}
