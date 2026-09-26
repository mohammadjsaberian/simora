package identity_test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"simora/contract/events"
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
	configloader "simora/pkg/config"
	"simora/pkg/hasher"
	"simora/pkg/testdb"
)

var (
	testDB *psql.PsqlDB
	testUC *telegramauth.Service

	ctx       context.Context
	publisher *recordingPublisher
)

type recordingPublisher struct {
	events []events.TenantCreated
}

func (p *recordingPublisher) PublishTenantCreated(_ context.Context, event events.TenantCreated) error {
	p.events = append(p.events, event)
	return nil
}

func TestMain(m *testing.M) {

	var cfg config.Config
	if err := configloader.Load("../../../../../env/user.yml", &cfg); err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dbConfig := cfg.User.DB.PostgreSQL
	dbConfig.DBName += "_test"
	if err := testdb.PreparePostgreSQL(testdb.PostgreSQLConfig{
		Host: dbConfig.Host, Port: dbConfig.Port, Username: dbConfig.Username,
		Password: dbConfig.Password, DBName: dbConfig.DBName, SSLMode: dbConfig.SSLMode,
	}, "internal/user/repository/psql/migrations"); err != nil {
		log.Fatalf("failed to prepare user test database: %v", err)
	}
	testDB = psql.New(dbConfig)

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
	publisher = &recordingPublisher{}

	testUC = telegramauth.New(
		userService,
		tenantService,
		roleService,
		publisher,
		telegramauth.BusinessBootstrap{
			Currency: "IRR",
			Timezone: "Asia/Tehran",
		},
		txManager,
	)

	ctx = context.Background()
}

func cleanup() {
	publisher.events = nil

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

	require.Len(t, publisher.events, 1)
	require.Equal(t, "telegram-company", publisher.events[0].Name)
	require.Equal(t, "education", publisher.events[0].BusinessType)
	require.Equal(t, "IRR", publisher.events[0].Currency)
	require.Equal(t, "Asia/Tehran", publisher.events[0].Timezone)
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
	require.Len(t, publisher.events, 1)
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
