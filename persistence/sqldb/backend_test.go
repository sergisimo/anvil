package sqldb_test

import (
	"context"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/sergisimo/anvil/persistence/sqldb"
)

const (
	dialectPostgres = "postgres"
	dialectMySQL    = "mysql"
)

type backend struct {
	name    string
	dialect string
	start   func(t *testing.T) gorm.Dialector
	setup   func(t *testing.T, db *gorm.DB)
}

func backends() []backend {
	return []backend{
		{
			name:    dialectPostgres,
			dialect: dialectPostgres,
			start:   startPostgres,
			setup: func(t *testing.T, db *gorm.DB) {
				t.Helper()
				err := db.Exec("ALTER TABLE users ALTER COLUMN tags TYPE text[] USING tags::text[]").Error
				require.NoError(t, err, "failed to turn the tags column into an array")
			},
		},
		{
			name:    dialectMySQL,
			dialect: dialectMySQL,
			start:   startMySQL,
		},
	}
}

func unsupportedOn(dialects ...string) map[string]error {
	errs := make(map[string]error, len(dialects))
	for _, dialect := range dialects {
		errs[dialect] = sqldb.ErrUnsupportedOperator
	}

	return errs
}

func caseErr(b backend, wantErr error, wantErrOn map[string]error) error {
	if err, ok := wantErrOn[b.dialect]; ok {
		return err
	}

	return wantErr
}

func startPostgres(t *testing.T) gorm.Dialector {
	t.Helper()

	container, err := tcpostgres.Run(
		t.Context(),
		"postgres:18.6",
		tcpostgres.WithDatabase("acme"),
		tcpostgres.WithUsername("acme"),
		tcpostgres.WithPassword("acme"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err, "failed to start postgres container")

	t.Cleanup(func() {
		err := container.Terminate(context.Background())
		require.NoError(t, err, "failed to stop postgres container")
	})

	dsn, err := container.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err, "failed to get postgres connection string")

	return postgres.Open(dsn)
}

func startMySQL(t *testing.T) gorm.Dialector {
	t.Helper()

	image := "mysql:8.0.22"
	if runtime.GOARCH == "arm64" {
		image = "mysql/mysql-server:8.0.22"
	}

	container, err := tcmysql.Run(
		t.Context(),
		image,
		tcmysql.WithDatabase("acme"),
		tcmysql.WithUsername("acme"),
		tcmysql.WithPassword("acme"),
	)
	require.NoError(t, err, "failed to start mysql container")

	t.Cleanup(func() {
		err := container.Terminate(context.Background())
		require.NoError(t, err, "failed to stop mysql container")
	})

	dsn, err := container.ConnectionString(t.Context(), "charset=utf8mb4", "parseTime=True")
	require.NoError(t, err, "failed to get mysql connection string")

	return mysql.Open(dsn)
}
