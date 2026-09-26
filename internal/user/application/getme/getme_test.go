package getme_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"simora/internal/user/application/getme"
	"simora/internal/user/application/register"
	"simora/internal/user/config"
	"simora/internal/user/entity"
	"simora/internal/user/repository/psql"

	rolerepo "simora/internal/user/repository/psql/role"
	tenantrepo "simora/internal/user/repository/psql/tenant"
	userrepo "simora/internal/user/repository/psql/user"

	roleservice "simora/internal/user/service/role"
	tenantservice "simora/internal/user/service/tenant"
	userservice "simora/internal/user/service/user"

	"simora/pkg/auth"
	configloader "simora/pkg/config"
	"simora/pkg/hasher"
	"simora/pkg/testdb"
)

// TODO->fix this test
var (
	testDB *psql.PsqlDB

	registerUC *register.Service
	getMeUC    *getme.Service

	userService *userservice.Service

	ctx context.Context
)

func TestMain(m *testing.M) {
	var cfg config.Config

	if err := configloader.Load(
		"../../../../env/user.yml",
		&cfg,
	); err != nil {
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

	code := m.Run()

	cleanup()

	os.Exit(code)
}

func setup() {
	userRepo := userrepo.New(testDB)
	tenantRepo := tenantrepo.New(testDB)
	roleRepo := rolerepo.New(testDB)

	userService = userservice.New(
		userRepo,
		hasher.New(),
	)

	tenantService := tenantservice.New(
		tenantRepo,
	)

	roleService := roleservice.New(
		roleRepo,
	)

	authService := auth.New(
		"test-secret",
		time.Hour,
		time.Hour*24*7,
	)

	txManager := psql.NewTxManager(
		testDB,
	)

	registerUC = register.New(
		userService,
		tenantService,
		roleService,
		authService,
		register.NopEventPublisher{},
		register.BusinessBootstrap{Currency: "IRR", Timezone: "Asia/Tehran"},
		txManager,
	)

	getMeUC = getme.New(
		userService,
		tenantService,
		roleService,
		getme.BusinessBootstrap{Currency: "IRR", Timezone: "Asia/Tehran"},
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

func TestGetMe_Success(t *testing.T) {
	cleanup()

	registerResp, err := registerUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "company-one",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "owner@test.com",
			Password:     "Password@123",
		},
	)

	require.NoError(t, err)
	require.NotZero(t, registerResp.User.ID)
	require.NotZero(t, registerResp.Tenant.ID)

	user, err := userService.GetByID(
		ctx,
		registerResp.User.ID,
	)

	require.NoError(t, err)
	require.Equal(
		t,
		registerResp.User.ID,
		user.ID,
	)

	result, err := getMeUC.GetMe(
		ctx,
		registerResp.User.ID,
	)

	require.NoError(t, err)
	require.NotNil(t, result)

	require.Equal(
		t,
		registerResp.User.ID,
		result.ID,
	)

	require.Equal(
		t,
		"owner@test.com",
		result.Email,
	)

	require.NotEmpty(
		t,
		result.Tenant.Name,
	)
	require.Equal(t, "IRR", result.Tenant.Currency)
	require.Equal(t, "Asia/Tehran", result.Tenant.Timezone)

	require.NotEmpty(
		t,
		result.Role.Name,
	)
}

func TestGetMe_UserNotFound(t *testing.T) {
	cleanup()

	_, err := getMeUC.GetMe(
		ctx,
		999999,
	)

	require.Error(t, err)
}
