	package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	
	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"
	"github.com/Rtran04/metropulse/internal/database"
	"github.com/Rtran04/metropulse/internal/wmata"
)
	
	
	
func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialize database
	db, err := database.NewDB("data/metropulse.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Println("Database initialized")

	// Get Kafka broker from environment variable
	kafkaBroker := os.Getenv("KAFKA_BROKER")
	if kafkaBroker == "" {
		kafkaBroker = "localhost:9092" // Default for local dev
	}

	// Create Kafka consumer
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaBroker},  // ← Use variable instead
		Topic:   "train.predictions",
		GroupID: "metropulse-consumer",
	})
	defer reader.Close()

	log.Println("Consumer started, waiting for Kafka messages...")

	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("Error reading message: %v", err)
			continue
		}

		var predictions wmata.PredictionsResponse
		if err := json.Unmarshal(msg.Value, &predictions); err != nil {
			log.Printf("Error unmarshaling: %v", err)
			continue
		}

		// Save to database
		if err := db.SavePredictions(&predictions); err != nil {
			log.Printf("Error saving: %v", err)
		} else {
			log.Printf("Saved %d predictions from Kafka (fetched at %s)",
				len(predictions.Trains),
				predictions.FetchedAt.Format("15:04:05"))
		}
	}
}