package login_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"simora/internal/user/application/login"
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

var (
	testDB *psql.PsqlDB

	registerUC *register.Service
	loginUC    *login.Service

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

	tokenService := auth.New(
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
		tokenService,
		register.NopEventPublisher{},
		register.BusinessBootstrap{Currency: "IRR", Timezone: "Asia/Tehran"},
		txManager,
	)

	loginUC = login.New(
		userService,
		tokenService,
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

func TestLogin_Success(t *testing.T) {
	cleanup()

	_, err := registerUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "company-one",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "owner@test.com",
			Password:     "Password@123",
		},
	)

	require.NoError(t, err)

	resp, err := loginUC.Login(
		ctx,
		login.LoginRequest{
			Email:    "owner@test.com",
			Password: "Password@123",
		},
	)

	require.NoError(t, err)
	require.NotNil(t, resp)

	require.Equal(
		t,
		"owner@test.com",
		resp.User.Email,
	)

	require.NotZero(
		t,
		resp.User.ID,
	)

	require.NotEmpty(
		t,
		resp.Auth.AccessToken,
	)

	require.NotEmpty(
		t,
		resp.Auth.RefreshToken,
	)
}

func TestLogin_UserNotFound(t *testing.T) {
	cleanup()

	_, err := loginUC.Login(
		ctx,
		login.LoginRequest{
			Email:    "notfound@test.com",
			Password: "Password@123",
		},
	)

	require.Error(t, err)
}

func TestLogin_WrongPassword(t *testing.T) {
	cleanup()

	_, err := registerUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "company-one",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "owner@test.com",
			Password:     "Password@123",
		},
	)

	require.NoError(t, err)

	_, err = loginUC.Login(
		ctx,
		login.LoginRequest{
			Email:    "owner@test.com",
			Password: "WrongPassword@123",
		},
	)

	require.Error(t, err)
}

func TestLogin_ValidationError(t *testing.T) {
	cleanup()

	_, err := loginUC.Login(
		ctx,
		login.LoginRequest{
			Email:    "",
			Password: "",
		},
	)

	require.Error(t, err)
}
