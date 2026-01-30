package main

import (
	"syscall"
	"os/signal"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
	"strconv"
	"net"

	"google.golang.org/grpc"
	grpcserver "github.com/Rtran04/metropulse/internal/grpc"
	pb "github.com/Rtran04/metropulse/proto"
	"github.com/Rtran04/metropulse/internal/kafka"
	"github.com/joho/godotenv"
	"github.com/Rtran04/metropulse/internal/database"
	"github.com/Rtran04/metropulse/internal/storage"
	"github.com/Rtran04/metropulse/internal/wmata" 
)
const (
	pollInterval = 30 * time.Second
)

var stationCodes = []string{
	"A01", // Metro Center - Red Line
	"C01", // Metro Center - Blue/Orange/Silver
	"B01", // Gallery Place - Red Line
	"F01", // Gallery Place - Green/Yellow
	"D03", // L'Enfant Plaza - Blue/Orange/Silver
	"F03", // L'Enfant Plaza - Green/Yellow
}

func main() {
// load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}
	// get WMATA API key from environment variable
	apiKey := os.Getenv("WMATA_API_KEY")
	if apiKey == "" {
		log.Fatal("WMATA_API_KEY environment variable is required")
	}

	// initialize WMATA client
	client := wmata.NewClient(apiKey)

	// initalize file storage
	store := storage.NewFileStorage("data/predictions.json")
	historyStore := storage.NewHistoryStorage("data/history")

	// Initialize database
	db, err := database.NewDB("data/metropulse.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Println("Database initialized")

	go startGRPCServer(db)

	// initialized kafka producer
	kafkaBroker := os.Getenv("KAFKA_BROKER")
	if kafkaBroker == "" {
		kafkaBroker = "localhost:9092" // Default for local development
	}

	kafkaProducer := kafka.NewProducer(
		[]string{kafkaBroker},
		"train.predictions",
	)
	defer kafkaProducer.Close()
	log.Println("Kafka producer initialized")

	// create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// start polling goroutine
	log.Printf("Starting collector - polling every %v", pollInterval)
	go startCollector(ctx, client, store, historyStore, db, kafkaProducer)

	// startup HTTP server
	startServer(store, historyStore, db, cancel)
}


// startCollector runs in the background, fetching predictions periodically
func startCollector(ctx context.Context, client *wmata.Client, store *storage.FileStorage, 
	history *storage.HistoryStorage, db *database.DB, producer *kafka.Producer) {
	// Fetch all stations on startup
	for _, code := range stationCodes {
		fetchAndStore(ctx, client, store, history, db, producer, code)
	}

	// ticker for periodic fetches
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select{
		case <-ctx.Done():
			log.Println("Collector shutting down...")
			return
		case <-ticker.C:
			for _, code := range stationCodes {
				fetchAndStore(ctx, client, store, history, db, producer, code)
}
		}
	}

}

// feetchAndStore gets data from WMATA and saves it to file storage
func fetchAndStore(ctx context.Context, client *wmata.Client, store *storage.FileStorage, history *storage.HistoryStorage, db *database.DB,
	producer *kafka.Producer, stationCode string) {
	log.Printf("[%s] Fetching predictions for station %s...", time.Now().Format("15:04:05"), stationCode)

	predictions, err := client.GetTrainPredictions(stationCode)
	if err != nil {
		log.Printf("Failed to fetch predictions:  %v", err)
		return
	}

	log.Printf("Received %d predictions", len(predictions.Trains))

	// save to latest main file
	if err := store.Save(predictions); err != nil {
		log.Printf("Failed to save predictions: %v", err)
		return
	}

	// save to history
	if err := history.Save(predictions); err != nil {
		log.Printf("Failed to save to history: %v", err)
		// non critical so return not needed
	}

	// save to database
	if err := db.SavePredictions(predictions); err != nil {
		log.Printf("Failed to save predictions to database: %v", err)
	}

	// publish to kafka
	if err := producer.PublishPredictions(ctx, predictions); err != nil {
		log.Printf("Failed to publish to Kafka: %v", err)
	} else {
		log.Printf("Published to Kafka")
	}

		// log info
	if len(predictions.Trains) > 0 {
		nextTrain := predictions.Trains[0]
		log.Printf("Next train: %s line to %s in %s minutes",
		nextTrain.Line, 
		nextTrain.DestinationName, 
		nextTrain.Min)
	}
}

// startServer sets up and runs the HTTP server
func startServer(store *storage.FileStorage, history *storage.HistoryStorage, db *database.DB, cancelFunc context.CancelFunc) {
	// Add CORS middleware
	enableCORS := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			
			next(w, r)
		}
	}

	mux := http.NewServeMux()

	// Update all your handlers to use enableCORS
	mux.HandleFunc("/predictions", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		handlePredictions(w, r, store)
	}))

	mux.HandleFunc("/history", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		handleHistory(w, r, history)
	}))

	mux.HandleFunc("/health", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	}))

	mux.HandleFunc("/db/predictions", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		handleQuery(w, r, db)
	}))

	mux.HandleFunc("/stats", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		handleStats(w, r, db)
	}))
	server := &http.Server{
		Addr: ":8080",
		Handler: mux,
	}
	// handle shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutdown signal received, shutting down server...")
		cancelFunc() // stops the collector

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Println("Server started on :8080")
	log.Println("Endpoints:")
	log.Println("   GET /predictions - Latest train predictions")
	log.Println("   GET /history     - Historical snapshots")
	log.Println("   GET /query       - Query database (supports filters)")
	log.Println("   GET /stats       - Line statistics")
	log.Println("   GET /health      - Health check")
	log.Println("\nPress Ctrl+C to stop")

	if err:= server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}

	log.Println("Server has stopped")
}


func handlePredictions(w http.ResponseWriter, r *http.Request, store *storage.FileStorage) {
	predictions, err := store.Load()
	if err != nil {
		http.Error(w, "Failed to load predictions", http.StatusInternalServerError)
		log.Printf("error loading predictions: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(predictions); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

func handleHistory(w http.ResponseWriter, r *http.Request, history *storage.HistoryStorage) {
	snapshots, err := history.LoadAll()
	if err != nil {
		http.Error (w, "Failed to load history", http.StatusInternalServerError)
		log.Printf("error loading history: %v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"count": len(snapshots),
		"snapshots": snapshots,
	}); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// HandleQuery queries the database with filters
// params: line, station, hours, limit
func handleQuery (w http.ResponseWriter, r *http.Request, db *database.DB) {
	// parse query params
	line := r.URL.Query().Get("line")
	station := r.URL.Query().Get("station")
	hoursStr := r.URL.Query().Get("hours")
	limitStr := r.URL.Query().Get("limit")

	// default to last 1 hour
	hours := 1
	if hoursStr != "" {
		if h, err := strconv.Atoi (hoursStr); err == nil{
			hours = h
		}
	}

	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	opts := database.QueryOptions{
		Line: line,
		LocationCode: station,
		StartTime: time.Now().Add(-time.Duration(hours) * time.Hour),
		EndTime: time.Now(),
		Limit: limit,
	}

	predictions, err := db.GetPredictions(opts)
	if err != nil {
		http.Error(w, "Failed to query database", http.StatusInternalServerError)
		log.Printf("Database query error: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count": len(predictions),
		"filters": opts,
		"predictions": predictions,
	})
}

// handleStates returns stats for a line
// query parameters: line, hours
func handleStats(w http.ResponseWriter, r *http.Request, db *database.DB) {
	line := r.URL.Query().Get("line")
	if line == "" {
		http.Error(w, "line parameter is required", http.StatusBadRequest)
		return
	}

	// Parse hours parameter (default to 24)
	hoursStr := r.URL.Query().Get("hours")
	hours := 24
	if hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil {
			hours = h
		}
	}

	// Calculate since time
	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	
	stats, err := db.GetLineStats(line, since)
	if err != nil {
		http.Error(w, "Failed to get line stats", http.StatusInternalServerError)
		log.Printf("Error getting line stats: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"line":  line,
		"since": since,
		"stats": stats,
	})

}

func startGRPCServer(db *database.DB) {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen on port 50051: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterMetroPulseServiceServer(grpcServer, grpcserver.NewServer(db))

	log.Println("gRPC server started on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}