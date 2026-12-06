package integration_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	permission "github.com/Vitorpignataro/laravel-go-permission"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const testDatabaseURL = "postgres://prbac:prbac_test@127.0.0.1:55432/prbac_test?sslmode=disable"

// testUser represents a synthetic authenticated
// application user.
type testUser struct {
	ID            int64
	Name          string
	Email         string
	Password      string
	RememberToken *string
}

// integrationDSN prevents the native integration tests
// from accidentally using the development database.
func integrationDSN(t *testing.T) string {
	t.Helper()

	dsn := os.Getenv("PRBAC_E2E_DATABASE_URL")

	if dsn == "" {
		t.Skip("PRBAC_E2E_DATABASE_URL is not configured")
	}

	if dsn != testDatabaseURL {
		t.Fatal(
			"native integration tests require the dedicated test database",
		)
	}

	return dsn
}

// newLaravelClient boots an isolated Laravel application.
func newLaravelClient(
	t *testing.T,
	routes laravel.Routes,
) *laraveltest.Client {
	t.Helper()

	dsn := integrationDSN(t)

	env := config.NewEnv(
		map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "false",
			"APP_KEY":              crypt.GenerateKey(crypt.AES256CBC),
			"DATABASE_URL":         dsn,
			"DB_READ_HOSTS":        "",
			"DB_STICKY":            "false",
			"BCRYPT_ROUNDS":        "4",
			"CACHE_STORE":          "memory",
			"SESSION_DRIVER":       "memory",
			"FEATURE_STORE":        "memory",
			"WORKFLOW_STORE":       "memory",
			"QUEUE_CONNECTION":     "sync",
			"BROADCAST_CONNECTION": "discard",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"SMS_SENDER":           "log",
			"OTEL_SDK_DISABLED":    "true",
		},
	)

	return laraveltest.New(
		t,
		laravel.Options{
			Env: env,

			Packages: []laravel.Package{
				permission.New(),
			},

			Drivers: []db.Driver{
				postgres.Driver,
			},

			Routes: routes,

			Middleware: func(
				m *laravel.Middleware,
				cfg *config.Config,
			) {
				m.Web.Append(
					auth.Session[testUser]{},
				)
			},
		},
	)
}

// TestPrepareDatabase applies the real registered
// package migrations before the integration suite.
func TestPrepareDatabase(t *testing.T) {
	if os.Getenv("PRBAC_PREPARE_DATABASE") != "1" {
		t.Skip("database preparation is not enabled")
	}

	client := newLaravelClient(
		t,
		laravel.Routes{},
	)

	client.Command("migrate").
		AssertSuccessful()

	client.Command("migrate:status").
		AssertSuccessful()
}

// openIntegrationDatabase opens the dedicated test pool.
func openIntegrationDatabase(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open(
		"pgx",
		integrationDSN(t),
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	return db
}

func requireSuccess(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}
