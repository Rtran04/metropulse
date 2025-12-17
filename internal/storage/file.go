package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"


	"github.com/Rtran04/metropulse/internal/wmata"
)

// FileStorage handles saving and loading predictions to/from json files

type FileStorage struct {
	filePath string
}

// NewFileStorage creates a new file storage instance
func NewFileStorage (filePath string) *FileStorage {
	return &FileStorage{filePath: filePath,
	}
}

// save writes predictions into a json file
func (fs *FileStorage) Save(predictions *wmata.PredictionsResponse) error {
	// create directory if it doesnt exist
	dir := filepath.Dir(fs.filePath)
	if err := os.MkdirAll (dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// marhsal to JSON with indentation for readability
	data, err := json.MarshalIndent(predictions, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal predictions: %w", err)
	}
	// write to file
	if err := os.WriteFile(fs.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write predictions to file: %w", err)
	}

	return nil
}

// load reads predictions from the JSON file
func (fs *FileStorage) Load() (*wmata.PredictionsResponse, error) {
	data, err := os.ReadFile(fs.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("predictions file not found(has the collector been run yet?)")
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
		}
		var predictions wmata.PredictionsResponse
		if err := json.Unmarshal(data, &predictions); err != nil {
			return nil, fmt.Errorf("failed to unmarshal predictions: %w", err)
		}
		return &predictions, nil
}

// HistoryStorage keeps timestamped snapshots of predictions
type HistoryStorage struct {
	dirPath string
}

// NewHistoryStorage creates a new history storage instance
func NewHistoryStorage(dirPath string) *HistoryStorage {
	return &HistoryStorage{dirPath: dirPath,
	}
}

// save writes predictions with a timestamped filename
func (hs *HistoryStorage) Save(predictions *wmata.PredictionsResponse) error {
	// create directory if it doesnt exist
	if err := os.MkdirAll(hs.dirPath, 0755); err != nil {
		return fmt.Errorf("failed to create history directory: %w", err)
	}

	// create filename with timestamp: predictiosn_YYYY-MM-DD_HH-MM-SS.json
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	fileName := fmt.Sprintf("predictions_%s.json", timestamp)
	filePath := filepath.Join(hs.dirPath, fileName)

	// marshal to JSON
	data, err := json.MarshalIndent(predictions, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal predictions: %w", err)
	}

	// write to file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write history file: %w", err)
	}

	// clean up old files (keep last 100)
	go hs.cleanup()

	return nil
}

// LoadAll reads all historical snapshots
func (hs *HistoryStorage) LoadAll() ([]*wmata.PredictionsResponse, error) {
	// check if directory exists
	if _, err := os.Stat(hs.dirPath); os.IsNotExist(err) {
		return []*wmata.PredictionsResponse{}, nil // no history yet
	}

	// read all files in directory
	files, err := os.ReadDir(hs.dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read history directory: %w", err)
	}

	var snapshots []*wmata.PredictionsResponse

	for _,file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") {
			continue
		}
		filePath := filepath.Join(hs.dirPath, file.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue // skip problematic files
		}

		var predictions wmata.PredictionsResponse
		if err := json.Unmarshal(data, &predictions); err != nil {
			continue // skip problematic files
		}

		snapshots = append(snapshots, &predictions)
	}

	// sort by timestamp (newest to first)
	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].FetchedAt.After(snapshots[j].FetchedAt)
	})

	return snapshots, nil
}

// cleanup removes old history files, keeping only the latest 100
func (hs *HistoryStorage) cleanup() {
	files, err := os.ReadDir(hs.dirPath)
	if err != nil {
		return
	}

	// filter json files
	var jsonFiles []os.DirEntry
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			jsonFiles = append(jsonFiles, file)
		}
	}

	// if we have over 100 files, delete the oldest
	if len(jsonFiles) > 100 {
		// sort by name (timestamped filenames)
		sort.Slice(jsonFiles, func(i, j int) bool {
			return jsonFiles[i].Name() < jsonFiles[j].Name()
		})

		// delete oldest files
		for i := 0; i < len(jsonFiles)-100; i++ {
			filePath := filepath.Join(hs.dirPath, jsonFiles[i].Name())
			os.Remove(filePath)
		}
	}
}
