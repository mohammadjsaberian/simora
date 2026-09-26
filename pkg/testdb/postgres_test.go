package testdb

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPreparePostgreSQLRefusesDevelopmentDatabase(t *testing.T) {
	err := PreparePostgreSQL(PostgreSQLConfig{DBName: "simora_user_db"}, "unused")
	require.EqualError(t, err, `refusing to use non-test database "simora_user_db"`)
}
