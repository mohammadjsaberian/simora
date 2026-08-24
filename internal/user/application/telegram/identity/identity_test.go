package identity_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"simora/internal/user/config"
	"simora/internal/user/entity"
	"simora/internal/user/repository/psql"

	rolerepo "simora/internal/user/repository/psql/role"
	tenantrepo "simora/internal/user/repository/psql/tenant"
	userrepo "simora/internal/user/repository/psql/user"

	telegramauth "simora/internal/user/application/telegram/identity"

	roleservice "simora/internal/user/service/role"
	tenantservice "simora/internal/user/service/tenant"
	userservice "simora/internal/user/service/user"
	"simora/pkg/auth"
	"simora/pkg/hasher"
)

var (
	testDB *psql.PsqlDB
	testUC *telegramauth.Service

	ctx context.Context
)

func TestMain(m *testing.M) {

	cfg := config.Load("../../../../../env/user.yml")

	testDB = psql.New(
		cfg.User.DB.PostgreSQL,
	)

	setup()

	cleanup()

	code := m.Run()

	cleanup()

	os.Exit(code)
}

func setup() {

	tenantRepo := tenantrepo.New(testDB)
	roleRepo := rolerepo.New(testDB)
	userRepo := userrepo.New(testDB)

	tenantService := tenantservice.New(
		tenantRepo,
	)

	roleService := roleservice.New(
		roleRepo,
	)

	userService := userservice.New(
		userRepo,
		hasher.New(),
	)

	txManager := psql.NewTxManager(
		testDB,
	)

	testUC = telegramauth.New(
		userService,
		tenantService,
		roleService,
		auth.New("test-secret", time.Hour, time.Hour),
		txManager,
	)

	ctx = context.Background()
}

func cleanup() {

	_, err := testDB.Conn().Exec(`
		TRUNCATE
			users,
			tenants
		RESTART IDENTITY
		CASCADE
	`)

	if err != nil {
		panic(err)
	}
}

func TestGetOrCreate_Success(t *testing.T) {

	cleanup()

	_, err := testUC.GetOrCreate(
		ctx,
		telegramauth.GetOrCreateRequest{
			TelegramUserID: 123456789,
			TenantName:     "telegram-company",
			BusinessType:   entity.TenantBusinessEducation,
		},
	)

	require.NoError(
		t,
		err,
	)

	var (
		userCount   int
		tenantCount int
	)

	err = testDB.Conn().QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM users WHERE telegram_user_id = $1`,
		int64(123456789),
	).Scan(&userCount)

	require.NoError(
		t,
		err,
	)

	err = testDB.Conn().QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM tenants WHERE name = $1`,
		"telegram-company",
	).Scan(&tenantCount)

	require.NoError(
		t,
		err,
	)

	require.Equal(
		t,
		1,
		userCount,
	)

	require.Equal(
		t,
		1,
		tenantCount,
	)
}

func TestGetOrCreate_ExistingUser(t *testing.T) {

	cleanup()

	req := telegramauth.GetOrCreateRequest{
		TelegramUserID: 123456789,
		TenantName:     "telegram-company",
		BusinessType:   entity.TenantBusinessEducation,
	}

	_, err := testUC.GetOrCreate(
		ctx,
		req,
	)

	require.NoError(
		t,
		err,
	)

	_, err = testUC.GetOrCreate(
		ctx,
		telegramauth.GetOrCreateRequest{
			TelegramUserID: 123456789,

			// These should not be required
			// because the user already exists.
			TenantName:   "",
			BusinessType: "",
		},
	)

	require.NoError(
		t,
		err,
	)

	var userCount int

	err = testDB.Conn().QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM users WHERE telegram_user_id = $1`,
		int64(123456789),
	).Scan(&userCount)

	require.NoError(
		t,
		err,
	)

	require.Equal(
		t,
		1,
		userCount,
	)
}

func TestGetOrCreate_ValidationError(t *testing.T) {

	cleanup()

	_, err := testUC.GetOrCreate(
		ctx,
		telegramauth.GetOrCreateRequest{
			TelegramUserID: 0,
			TenantName:     "telegram-company",
			BusinessType:   entity.TenantBusinessEducation,
		},
	)

	require.Error(
		t,
		err,
	)
}

func TestGetOrCreate_CreateValidationError(t *testing.T) {

	cleanup()

	_, err := testUC.GetOrCreate(
		ctx,
		telegramauth.GetOrCreateRequest{
			TelegramUserID: 123456789,
			TenantName:     "",
			BusinessType:   entity.TenantBusinessEducation,
		},
	)

	require.Error(
		t,
		err,
	)

	var userCount int

	err = testDB.Conn().QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM users WHERE telegram_user_id = $1`,
		int64(123456789),
	).Scan(&userCount)

	require.NoError(
		t,
		err,
	)

	require.Equal(
		t,
		0,
		userCount,
	)
}
