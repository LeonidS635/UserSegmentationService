package tests

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/LeonidS635/UserSegmentationService/internal/server/handlers"
	"github.com/LeonidS635/UserSegmentationService/internal/storage/database/postgres"
	"github.com/LeonidS635/UserSegmentationService/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
)

var (
	testDB     *pgxpool.Pool
	testServer *http.ServeMux
)

func TestMain(m *testing.M) {
	pool, err := dockertest.NewPool("")
	if err != nil {
		log.Fatalf("could not connect to docker: %s", err)
	}

	resource, err := pool.RunWithOptions(
		&dockertest.RunOptions{
			Repository: "postgres",
			Tag:        "17-alpine",
			Env: []string{
				"POSTGRES_PASSWORD=test",
				"POSTGRES_USER=test",
				"POSTGRES_DB=test_db",
				"listen_addresses = '*'",
			},
		}, func(config *docker.HostConfig) {
			config.AutoRemove = true
			config.RestartPolicy = docker.RestartPolicy{Name: "no"}
		},
	)
	if err != nil {
		log.Fatalf("could not start resource: %s", err)
	}

	testPort := resource.GetPort("5432/tcp")
	hostAndPort := resource.GetHostPort("5432/tcp")
	databaseUrl := fmt.Sprintf("postgres://test:test@%s/test_db?sslmode=disable", hostAndPort)

	log.Printf("Connecting to database on port %s", testPort)

	pool.MaxWait = 120 * time.Second
	if err = pool.Retry(
		func() error {
			db, err := sql.Open("postgres", databaseUrl)
			if err != nil {
				return err
			}
			return db.Ping()
		},
	); err != nil {
		log.Fatalf("could not connect to postgres: %s", err)
	}

	testDB, err = pgxpool.New(context.Background(), databaseUrl)
	if err != nil {
		log.Fatalf("failed to create connection pool: %s", err)
	}

	if err := initTestSchema(context.Background()); err != nil {
		log.Fatalf("failed to initialize test schema: %s", err)
	}

	createTestServer()

	code := m.Run()

	if testDB != nil {
		testDB.Close()
	}
	if err := pool.Purge(resource); err != nil {
		log.Fatalf("Could not purge resource: %s", err)
	}

	os.Exit(code)
}

func initTestSchema(ctx context.Context) error {
	createSchemaSQL := `
	-- Segments table
	CREATE TABLE IF NOT EXISTS segments
	(
		name        VARCHAR(100) PRIMARY KEY,
		description TEXT                     NOT NULL,
		created_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
		updated_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
	);
	
	-- Users table
	CREATE TABLE IF NOT EXISTS users
	(
		user_id BIGINT PRIMARY KEY
	);
	
	-- User-Segments table
	CREATE TABLE IF NOT EXISTS user_segments
	(
		user_id      BIGINT                   NOT NULL,
		segment_name VARCHAR(100)             NOT NULL,
		PRIMARY KEY (user_id, segment_name),
		FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE,
		FOREIGN KEY (segment_name) REFERENCES segments (name) ON DELETE CASCADE
	);
	
	-- Indexes
	CREATE INDEX IF NOT EXISTS idx_user_segments_user_id ON user_segments (user_id);
	CREATE INDEX IF NOT EXISTS idx_user_segments_segment_name ON user_segments (segment_name);
	CREATE INDEX IF NOT EXISTS idx_segments_created_at ON segments (created_at);
	
	-- Trigger for automatic update updated_at
	CREATE OR REPLACE FUNCTION update_updated_at_column() RETURNS TRIGGER AS
	$$
	BEGIN
		NEW.updated_at = NOW();
	RETURN NEW;
	END;
	$$ language 'plpgsql';
	
	CREATE TRIGGER update_segments_updated_at
	BEFORE UPDATE ON segments
	FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
	`

	_, err := testDB.Exec(ctx, createSchemaSQL)
	return err
}

func createTestServer() {
	storage := postgres.CreateUserSegmentsStorage(testDB)
	us := usecase.NewUserSegments(storage)
	handler := handlers.NewHandler(us)

	testServer = http.NewServeMux()
	testServer.HandleFunc("POST /users", handler.AddUser)
	testServer.HandleFunc("DELETE /users/{user_id}", handler.RemoveUser)

	testServer.HandleFunc("GET /segments", handler.GetAllSegments)
	testServer.HandleFunc("POST /segments", handler.CreateSegment)
	testServer.HandleFunc("GET /segments/{segment_name}", handler.GetSegment)
	testServer.HandleFunc("PUT /segments/{segment_name}", handler.UpdateSegment)
	testServer.HandleFunc("DELETE /segments/{segment_name}", handler.DeleteSegment)

	testServer.HandleFunc("POST /segments/{segment_name}/assign/users", handler.AssignSegmentToUsers)
	testServer.HandleFunc("POST /segments/{segment_name}/assign/percentage", handler.AssignSegmentToRandomUsers)
	testServer.HandleFunc("GET /segments/{segment_name}/users", handler.GetSegmentUsers)
	testServer.HandleFunc("DELETE /segments/{segment_name}/users", handler.RemoveUsersFromSegment)

	testServer.HandleFunc("GET /users", handler.GetAllUsers)
	testServer.HandleFunc("POST /users/{user_id}/segments", handler.AddUserToSegments)
	testServer.HandleFunc("GET /users/{user_id}/segments", handler.GetUserSegments)
	testServer.HandleFunc("DELETE /users/{user_id}/segments", handler.RemoveUserFromSegments)
}

func cleanupTestData(ctx context.Context) error {
	_, err := testDB.Exec(
		ctx, `
	TRUNCATE TABLE user_segments CASCADE;
	TRUNCATE TABLE segments CASCADE;
	TRUNCATE TABLE users CASCADE;
	`,
	)
	return err
}
