package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/rs/cors"
	"github.com/twmb/franz-go/pkg/sr"
	httpAdapter "telemetry-service/internal/adapters/http"
	"telemetry-service/internal/adapters/kafka"
	"telemetry-service/internal/adapters/repositories"
	"telemetry-service/internal/core/services"
)

func main() {
	fmt.Println("Starting Telemetry Service...")

	// 1. Dependency: PostgreSQL
	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		dbConnStr = "host=localhost port=5432 user=telemetry_user password=secretpassword dbname=telemetrydb sslmode=disable"
	}
	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to postgres: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping postgres: %v", err)
	}

	fmt.Println("Connected to Database.")

	// Create tables if they don't exist (Quick setup for demo purposes)
	initDB(db)

	repo := repositories.NewPostgresTelemetryRepository(db)

	// Since we are mocking our devices for now, let's insert a test device so we don't get 'device not found' out of the box
	_, _ = db.Exec("INSERT INTO devices (id, is_active) VALUES ('dev-1', true) ON CONFLICT DO NOTHING")
	_, _ = db.Exec("INSERT INTO devices (id, is_active) VALUES ('dev-2', false) ON CONFLICT DO NOTHING")

	// 2. Dependency: Kafka Publisher and Schema Registry
	kafkaBrokers := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokers == "" {
		kafkaBrokers = "localhost:9092"
	}
	
	schemaRegistryURL := os.Getenv("SCHEMA_REGISTRY_URL")
	if schemaRegistryURL == "" {
		schemaRegistryURL = "http://localhost:8081/apis/ccompat/v6"
	}

	srClient, err := sr.NewClient(sr.URLs(schemaRegistryURL))
	if err != nil {
		log.Fatalf("Failed to create schema registry client: %v", err)
	}

	publisher, err := kafka.NewKafkaEventPublisher(kafkaBrokers, srClient, "telemetry-recorded")
	if err != nil {
		log.Fatalf("Failed to create kafka publisher: %v", err)
	}
	defer publisher.Close()

	fmt.Println("Kafka Publisher initialized.")

	// 3. Application Use Cases (Core)
	service := services.NewTelemetryService(repo, publisher)

	// 4. Dependency: Kafka Consumer (Driver Adapter)
	consumer, err := kafka.NewTelemetryConsumer(kafkaBrokers, "telemetry-group-1", "telemetry-readings", service, srClient)
	if err != nil {
		log.Fatalf("Failed to create kafka consumer: %v", err)
	}
	defer consumer.Close()

	fmt.Println("Kafka Consumer initialized. Listening for messages...")

	// 5. Start consuming in the background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := consumer.Start(ctx); err != nil && err != context.Canceled {
			log.Fatalf("Consumer encountered fatal error: %v", err)
		}
	}()

	// 6. Dependency: HTTP REST API Server
	httpHandler := httpAdapter.NewTelemetryHandler(service)
	mux := http.ServeMux{}
	httpHandler.RegisterRoutes(&mux)

	go func() {
		fmt.Println("REST API Server listening on :8080")
		
		// Configure CORS
		c := cors.New(cors.Options{
			AllowedOrigins: []string{"http://localhost:4200"}, // Allow Angular dev server
			AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Origin", "Content-Type", "Accept"},
		})
		handler := c.Handler(&mux)

		if err := http.ListenAndServe(":8080", handler); err != nil {
			log.Fatalf("HTTP Server encountered fatal error: %v", err)
		}
	}()

	// Wait for termination signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("Shutting down gracefully...")
}

func initDB(db *sql.DB) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS devices (
			id VARCHAR(100) PRIMARY KEY,
			is_active BOOLEAN NOT NULL
		);
		CREATE TABLE IF NOT EXISTS temperature_readings (
			id SERIAL PRIMARY KEY,
			device_id VARCHAR(100) REFERENCES devices(id),
			value DOUBLE PRECISION NOT NULL,
			recorded_at TIMESTAMP NOT NULL
		);
	`)
	if err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}
}
