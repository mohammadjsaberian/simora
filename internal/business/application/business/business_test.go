package business_test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"simora/internal/business/adapter/psql"
	"simora/internal/business/application/business"
	"simora/internal/business/config"
	"simora/internal/business/entity"
	businessrepo "simora/internal/business/repository/psql/business"
	businessservice "simora/internal/business/service/business"

	configloader "simora/pkg/config"
	"simora/pkg/richerror"
	"simora/pkg/testdb"
)

var (
	testDB *psql.PsqlDB
	testUC *business.Service

	ctx context.Context
)

func TestMain(m *testing.M) {

	var cfg config.Config

	if err := configloader.Load(
		"../../../../env/business.yml",
		&cfg,
	); err != nil {
		log.Fatalf(
			"failed to load config: %v",
			err,
		)
	}

	dbConfig := cfg.Business.DB.PostgreSQL
	dbConfig.DBName += "_test"
	if err := testdb.PreparePostgreSQL(testdb.PostgreSQLConfig{
		Host: dbConfig.Host, Port: dbConfig.Port, Username: dbConfig.Username,
		Password: dbConfig.Password, DBName: dbConfig.DBName, SSLMode: dbConfig.SSLMode,
	}, "internal/business/repository/psql/migrations"); err != nil {
		log.Fatalf("failed to prepare business test database: %v", err)
	}
	testDB = psql.New(dbConfig)

	setup()

	cleanup()

	code := m.Run()

	cleanup()

	os.Exit(code)
}

func setup() {
	businessRepo := businessrepo.New(testDB)

	businessService := businessservice.New(
		businessRepo,
	)

	testUC = business.New(
		businessService,
	)

	ctx = context.Background()
}

func cleanup() {

	_, err := testDB.Conn().Exec(`
		TRUNCATE
			businesses
		RESTART IDENTITY
		CASCADE
	`)

	if err != nil {
		panic(err)
	}
}

func stringPtr(value string) *string {
	return &value
}

func TestBusiness_Create_Success(t *testing.T) {

	cleanup()

	resp, err := testUC.Create(
		ctx,
		business.CreateRequest{
			TenantID:     1,
			Name:         "Test Business",
			BusinessType: entity.BusinessTypeRetail,
			Currency:     "usd",
			Timezone:     "Asia/Tehran",
		},
	)

	require.NoError(t, err)
	require.NotNil(t, resp)

	require.NotZero(t, resp.ID)

	require.Equal(
		t,
		uint64(1),
		resp.TenantID,
	)

	require.Equal(
		t,
		"Test Business",
		resp.Name,
	)

	require.Equal(
		t,
		entity.BusinessTypeRetail,
		resp.BusinessType,
	)

	require.Equal(
		t,
		"USD",
		resp.Currency,
	)

	require.Equal(
		t,
		"Asia/Tehran",
		resp.Timezone,
	)

	require.NotZero(t, resp.CreatedAt)
	require.NotZero(t, resp.UpdatedAt)
}

func TestBusiness_Create_DuplicateTenant(t *testing.T) {

	cleanup()

	_, err := testUC.Create(
		ctx,
		business.CreateRequest{
			TenantID:     1,
			Name:         "First Business",
			BusinessType: entity.BusinessTypeRetail,
			Currency:     "USD",
			Timezone:     "Asia/Tehran",
		},
	)

	require.NoError(t, err)

	_, err = testUC.Create(
		ctx,
		business.CreateRequest{
			TenantID:     1,
			Name:         "Second Business",
			BusinessType: entity.BusinessTypeRetail,
			Currency:     "USD",
			Timezone:     "Asia/Tehran",
		},
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsAlreadyExists(err),
	)
}

func TestBusiness_Bootstrap_IsIdempotent(t *testing.T) {
	cleanup()

	req := business.CreateRequest{
		TenantID:     1,
		Name:         "Bootstrap Business",
		BusinessType: entity.BusinessTypeRetail,
		Currency:     "IRR",
		Timezone:     "Asia/Tehran",
	}

	first, err := testUC.Bootstrap(ctx, req)
	require.NoError(t, err)

	second, err := testUC.Bootstrap(ctx, req)
	require.NoError(t, err)
	require.Equal(t, first.ID, second.ID)

	var count int
	err = testDB.Conn().QueryRowContext(ctx, `SELECT COUNT(*) FROM businesses WHERE tenant_id = $1`, 1).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestBusiness_Create_ValidationError(t *testing.T) {

	cleanup()

	_, err := testUC.Create(
		ctx,
		business.CreateRequest{
			TenantID:     0,
			Name:         "",
			BusinessType: "INVALID",
			Currency:     "",
			Timezone:     "",
		},
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsInvalid(err),
	)
}

func TestBusiness_Create_RejectsSubtypeFromAnotherType(t *testing.T) {
	cleanup()
	subtype := "RESTAURANT"
	_, err := testUC.Create(ctx, business.CreateRequest{TenantID: 88, Name: "Mismatch", BusinessType: entity.BusinessTypeRetail, BusinessSubtype: &subtype, Currency: "USD", Timezone: "UTC"})
	require.True(t, richerror.IsInvalid(err))
}

func TestBusiness_GetByID_Success(t *testing.T) {

	cleanup()

	created, err := testUC.Create(
		ctx,
		business.CreateRequest{
			TenantID:     10,
			Name:         "Get By ID Business",
			BusinessType: entity.BusinessTypeEducation,
			Currency:     "USD",
			Timezone:     "Asia/Tehran",
		},
	)

	require.NoError(t, err)

	result, err := testUC.GetByID(
		ctx,
		created.ID,
	)

	require.NoError(t, err)
	require.NotNil(t, result)

	require.Equal(
		t,
		created.ID,
		result.ID,
	)

	require.Equal(
		t,
		uint64(10),
		result.TenantID,
	)

	require.Equal(
		t,
		"Get By ID Business",
		result.Name,
	)

	require.Equal(
		t,
		entity.BusinessTypeEducation,
		result.BusinessType,
	)
}

func TestBusiness_GetByID_NotFound(t *testing.T) {

	cleanup()

	_, err := testUC.GetByID(
		ctx,
		999999,
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsNotFound(err),
	)
}

func TestBusiness_GetByTenantID_Success(t *testing.T) {

	cleanup()

	created, err := testUC.Create(
		ctx,
		business.CreateRequest{
			TenantID:     20,
			Name:         "Tenant Business",
			BusinessType: entity.BusinessTypeFoodAndBeverage,
			Currency:     "EUR",
			Timezone:     "Europe/Istanbul",
		},
	)

	require.NoError(t, err)

	result, err := testUC.GetByTenantID(
		ctx,
		20,
	)

	require.NoError(t, err)
	require.NotNil(t, result)

	require.Equal(
		t,
		created.ID,
		result.ID,
	)

	require.Equal(
		t,
		uint64(20),
		result.TenantID,
	)

	require.Equal(
		t,
		"Tenant Business",
		result.Name,
	)
}

func TestBusiness_GetByTenantID_NotFound(t *testing.T) {

	cleanup()

	_, err := testUC.GetByTenantID(
		ctx,
		999999,
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsNotFound(err),
	)
}

func TestBusiness_Update_Success(t *testing.T) {

	cleanup()

	created, err := testUC.Create(
		ctx,
		business.CreateRequest{
			TenantID:     30,
			Name:         "Old Business",
			BusinessType: entity.BusinessTypeRetail,
			Currency:     "USD",
			Timezone:     "Asia/Tehran",
		},
	)

	require.NoError(t, err)

	result, err := testUC.Update(
		ctx,
		business.UpdateRequest{
			ID:              created.ID,
			Name:            "Updated Business",
			BusinessType:    entity.BusinessTypeHealthcare,
			BusinessSubtype: stringPtr("Clinic"),
			Description:     stringPtr("Updated description"),
			Currency:        "EUR",
			Timezone:        "Europe/Istanbul",
		},
	)

	require.NoError(t, err)
	require.NotNil(t, result)

	require.Equal(
		t,
		created.ID,
		result.ID,
	)

	require.Equal(
		t,
		uint64(30),
		result.TenantID,
	)

	require.Equal(
		t,
		"Updated Business",
		result.Name,
	)

	require.Equal(
		t,
		entity.BusinessTypeHealthcare,
		result.BusinessType,
	)

	require.NotNil(
		t,
		result.BusinessSubtype,
	)

	require.Equal(
		t,
		"CLINIC",
		*result.BusinessSubtype,
	)

	require.NotNil(
		t,
		result.Description,
	)

	require.Equal(
		t,
		"Updated description",
		*result.Description,
	)

	require.Equal(
		t,
		"EUR",
		result.Currency,
	)

	require.Equal(
		t,
		"Europe/Istanbul",
		result.Timezone,
	)
}

func TestBusiness_Update_NotFound(t *testing.T) {

	cleanup()

	_, err := testUC.Update(
		ctx,
		business.UpdateRequest{
			ID:           999999,
			Name:         "Updated Business",
			BusinessType: entity.BusinessTypeRetail,
			Currency:     "USD",
			Timezone:     "Asia/Tehran",
		},
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsNotFound(err),
	)
}

func TestBusiness_Update_ValidationError(t *testing.T) {

	cleanup()

	_, err := testUC.Update(
		ctx,
		business.UpdateRequest{
			ID:           0,
			Name:         "",
			BusinessType: "INVALID",
			Currency:     "",
			Timezone:     "",
		},
	)

	require.Error(t, err)

	require.True(
		t,
		richerror.IsInvalid(err),
	)
}
