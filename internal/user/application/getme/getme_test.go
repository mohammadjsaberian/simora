package getme_test

import (
	"context"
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
	"simora/pkg/hasher"
)

var (
	testDB *psql.PsqlDB

	registerUC *register.Service
	getMeUC    *getme.Service

	userService *userservice.Service

	ctx context.Context
)

func TestMain(m *testing.M) {

	cfg := config.Load(
		"../../../../env/user.yml",
	)

	testDB = psql.New(
		cfg.User.DB.PostgreSQL,
	)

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
		txManager,
	)

	getMeUC = getme.New(
		userService,
		tenantService,
		roleService,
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

	// Register must return a valid user ID.
	require.NotZero(
		t,
		registerResp.User.ID,
	)

	// Verify UserService.GetByID directly.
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

	// Verify GetMe use case.
	result, err := getMeUC.GetMe(
		ctx,
		registerResp.User.ID,
	)

	require.NoError(t, err)
	t.Logf(
		"register user id=%d, getme user id=%d",
		registerResp.User.ID,
		result.ID,
	)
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
