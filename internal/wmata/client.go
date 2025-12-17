package wmata

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL = "https://api.wmata.com"
)


// client wraps the WMATA API 
type Client struct {
	apiKey    string
	httpClient *http.Client
}

// train represents single train prediction
type Train struct {
	Car         	string `json:"Car"`
	Destination 	string `json:"Destination"`
	DestinationCode string `json:"DestinationCode"`
	DestinationName string `json:"DestinationName"`
	Group	   		string `json:"Group"`
	Line 	 		string `json:"Line"`
	LocationCode 	string `json:"LocationCode"`
	LocationName 	string `json:"LocationName"`
	Min 	 		string `json:"Min"` // minutes until arrival
}

// PredictionsResponse matches the WMATA API response structure
type PredictionsResponse struct {
	Trains []Train `json:"Trains"`
	FetchedAt time.Time `json:"fetched_at"` // for tracking
}

// NewClient creates a new WMATA API client
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetTrainPredictions fetches real-time predictions for a specific station
// stationCode examples: "A01" (Metro Center), "C01" (Metro Center), etc.
func (c *Client) GetTrainPredictions(stationCode string) (*PredictionsResponse, error) {
	url := fmt.Sprintf("%s/StationPrediction.svc/json/GetPrediction/%s", baseURL, stationCode)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// WMATA requries the API key in the header
	req.Header.Set("api_key", c.apiKey)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var predictions PredictionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&predictions); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	//fetch timestamp
	predictions.FetchedAt = time.Now()

	return &predictions, nil
}
// Common station codes for testing:
// A01 - Metro Center (Red Line platform)
// C01 - Metro Center (Blue/Orange/Silver platform)
// B01 - Gallery Place (Red Line)
// F01 - Gallery Place (Green/Yellow)
// All - All stations (large response)
