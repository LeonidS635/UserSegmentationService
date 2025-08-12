package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/LeonidS635/UserSegmentationService/internal/server/handlers"
	"github.com/LeonidS635/UserSegmentationService/internal/storage/database/postgres"
	"github.com/LeonidS635/UserSegmentationService/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
)

func initDB() (*pgxpool.Pool, error) {
	pgDSN := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSL_MODE"),
	)

	return pgxpool.New(context.Background(), pgDSN)
}

func initServerConnectionURL() string {
	return fmt.Sprintf("%s:%s", os.Getenv("SERVER_HOST"), os.Getenv("SERVER_PORT"))
}

func enableCORS(h *http.ServeMux) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			h.ServeHTTP(w, r)
		},
	)
}

func RegisterHandlers(us usecase.UserSegments) *http.ServeMux {
	handler := handlers.NewHandler(us)

	router := http.NewServeMux()
	router.HandleFunc("POST /users", handler.AddUser)
	router.HandleFunc("DELETE /users/{user_id}", handler.RemoveUser)

	router.HandleFunc("GET /segments", handler.GetAllSegments)
	router.HandleFunc("POST /segments", handler.CreateSegment)
	router.HandleFunc("GET /segments/{segment_name}", handler.GetSegment)
	router.HandleFunc("PUT /segments/{segment_name}", handler.UpdateSegment)
	router.HandleFunc("DELETE /segments/{segment_name}", handler.DeleteSegment)

	router.HandleFunc("POST /segments/{segment_name}/assign/users", handler.AssignSegmentToUsers)
	router.HandleFunc("POST /segments/{segment_name}/assign/percentage", handler.AssignSegmentToRandomUsers)
	router.HandleFunc("GET /segments/{segment_name}/users", handler.GetSegmentUsers)
	router.HandleFunc("DELETE /segments/{segment_name}/users", handler.RemoveUsersFromSegment)

	router.HandleFunc("GET /users", handler.GetAllUsers)
	router.HandleFunc("POST /users/{user_id}/segments", handler.AddUserToSegments)
	router.HandleFunc("GET /users/{user_id}/segments", handler.GetUserSegments)
	router.HandleFunc("DELETE /users/{user_id}/segments", handler.RemoveUserFromSegments)

	return router
}

func main() {
	serverURL := initServerConnectionURL()
	pool, err := initDB()
	if err != nil {
		log.Fatal(err)
	}

	storage := postgres.CreateUserSegmentsStorage(pool)
	us := usecase.NewUserSegments(storage)
	router := RegisterHandlers(us)

	log.Fatal(http.ListenAndServe(serverURL, enableCORS(router)))
}
