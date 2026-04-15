package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

type genderizeResponse struct {
	Count       *int    `json:"count"`
	Name        string  `json:"name"`
	Gender      *string `json:"gender"`
	Probability float64 `json:"probability"`
}

type successData struct {
	Name        string  `json:"name"`
	Gender      string  `json:"gender"`
	Probability float64 `json:"probability"`
	SampleSize  int     `json:"sample_size"`
	IsConfident bool    `json:"is_confident"`
	ProcessedAt string  `json:"processed_at"`
}

type successResponse struct {
	Status string      `json:"status"`
	Data   successData `json:"data"`
}

type errorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Status: "error", Message: message})
}

func classifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	name := r.URL.Query().Get("name")

	// Check if name param is missing entirely
	if _, ok := r.URL.Query()["name"]; !ok || strings.TrimSpace(name) == "" {
		writeError(w, http.StatusBadRequest, "Missing or empty name parameter")
		return
	}

	// Call Genderize API
	apiURL := fmt.Sprintf("https://api.genderize.io?name=%s", name)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Failed to reach upstream API")
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read upstream response")
		return
	}

	var gr genderizeResponse
	if err := json.Unmarshal(body, &gr); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse upstream response")
		return
	}

	// Edge cases: null gender or count == 0
	if gr.Gender == nil || gr.Count == nil || *gr.Count == 0 {
		writeError(w, http.StatusOK, "No prediction available for the provided name")
		return
	}

	sampleSize := *gr.Count
	probability := gr.Probability
	isConfident := probability >= 0.7 && sampleSize >= 100
	processedAt := time.Now().UTC().Format(time.RFC3339)

	writeJSON(w, http.StatusOK, successResponse{
		Status: "success",
		Data: successData{
			Name:        gr.Name,
			Gender:      *gr.Gender,
			Probability: probability,
			SampleSize:  sampleSize,
			IsConfident: isConfident,
			ProcessedAt: processedAt,
		},
	})
}

func main() {
	http.HandleFunc("/api/classify", classifyHandler)

	port := "8080"
	log.Printf("Server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
