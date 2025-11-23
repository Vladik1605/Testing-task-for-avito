package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"pr-reviewer-service/handlers"
	"pr-reviewer-service/repository"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	// Получаем параметры подключения к БД из переменных окружения
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "pr_reviewer_db")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode)

	// Подключаемся к БД с retry логикой
	var db *sql.DB
	var err error
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			log.Printf("Failed to open database (attempt %d/%d): %v", i+1, maxRetries, err)
			time.Sleep(2 * time.Second)
			continue
		}

		// Проверяем подключение
		if err := db.Ping(); err != nil {
			log.Printf("Failed to ping database (attempt %d/%d): %v", i+1, maxRetries, err)
			db.Close()
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}

	if db == nil {
		log.Fatalf("Failed to connect to database after %d attempts", maxRetries)
	}
	defer db.Close()

	log.Println("Database connection established")

	// Создаем репозиторий и handlers
	repo := repository.NewRepository(db)
	handlers := handlers.NewHandlers(repo)

	// Настраиваем роутинг
	mux := http.NewServeMux()

	mux.HandleFunc("/team/add", handlers.CreateTeam)
	mux.HandleFunc("/team/get", handlers.GetTeam)
	mux.HandleFunc("/users/setIsActive", handlers.SetUserActive)
	mux.HandleFunc("/users/getReview", handlers.GetUserReviewPRs)
	mux.HandleFunc("/pullRequest/create", handlers.CreatePullRequest)
	mux.HandleFunc("/pullRequest/merge", handlers.MergePullRequest)
	mux.HandleFunc("/pullRequest/reassign", handlers.ReassignReviewer)
	mux.HandleFunc("/health", handlers.HealthCheck)

	// Запускаем сервер
	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

