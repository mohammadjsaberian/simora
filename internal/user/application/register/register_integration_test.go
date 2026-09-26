package register_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"simora/contract/events"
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
	"simora/pkg/richerror"
	"simora/pkg/testdb"
)

var (
	testDB *psql.PsqlDB
	testUC *register.Service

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
	publisher = &recordingPublisher{}

	testUC = register.New(
		userService,
		tenantService,
		roleService,
		tokenService,
		publisher,
		register.BusinessBootstrap{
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

func TestRegister_Success(t *testing.T) {
	cleanup()

	resp, err := testUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "test-company",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "owner@test.com",
			Password:     "Password@123",
		},
	)

	require.NoError(t, err)
	require.NotNil(t, resp)

	require.NotZero(
		t,
		resp.User.ID,
	)

	require.Equal(
		t,
		"owner@test.com",
		resp.User.Email,
	)

	require.NotZero(
		t,
		resp.Tenant.ID,
	)

	require.Equal(
		t,
		"test-company",
		resp.Tenant.Name,
	)

	require.NotEmpty(
		t,
		resp.Auth.AccessToken,
	)

	require.NotEmpty(
		t,
		resp.Auth.RefreshToken,
	)
	require.Equal(t, []events.TenantCreated{{
		TenantID:     resp.Tenant.ID,
		Name:         "test-company",
		BusinessType: "education",
		Currency:     "IRR",
		Timezone:     "Asia/Tehran",
	}}, publisher.events)
}

func TestRegister_DuplicateTenant(t *testing.T) {
	cleanup()

	_, err := testUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "duplicate-company",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "first@test.com",
			Password:     "Password@123",
		},
	)

	require.NoError(t, err)

	_, err = testUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "duplicate-company",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "second@test.com",
			Password:     "Password@123",
		},
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsAlreadyExists(err),
	)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	cleanup()

	_, err := testUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "company-one",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "same@test.com",
			Password:     "Password@123",
		},
	)

	require.NoError(t, err)

	_, err = testUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "company-two",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "same@test.com",
			Password:     "Password@123",
		},
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsConflict(err),
	)
}

func TestRegister_ValidationError(t *testing.T) {
	cleanup()

	_, err := testUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   "",
			BusinessType: entity.TenantBusinessEducation,
			Email:        "invalid@test.com",
			Password:     "password123",
		},
	)

	require.Error(t, err)
}
