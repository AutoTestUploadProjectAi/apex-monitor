package integration

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apex-monitor/apex-monitor/src/db/database"
	"github.com/apex-monitor/apex-monitor/src/models/metric"
	"github.com/apex-monitor/apex-monitor/src/routes/metric_routes"
	"github.com/apex-monitor/apex-monitor/src/services/metric_service"
	"github.com/apex-monitor/apex-monitor/src/utils/config"
	"github.com/apex-monitor/apex-monitor/src/utils/logger"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func TestGetMetrics(t *testing.T) {
	// Setup
	cfg, err := config.LoadConfig("../config/config.json")
	if err != nil {
		t.Fatal(err)
	}
	
db, err := database.Connect(cfg)
	if err != nil {
		t.Fatal(err)
	}
	
defer db.Close()
	
	router := gin.Default()
	metric_service := metric_service.NewMetricService(db)
	metric_routes.SetupRoutes(router, metric_service)
	
	// Test case 1: Successful get metrics
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/metrics", nil)
	router.ServeHTTP(w, r)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d but got %d", http.StatusOK, w.Code)
	}
	
	var metrics []metric.Metric
	err = json.Unmarshal(w.Body.Bytes(), &metrics)
	if err != nil {
		t.Fatal(err)
	}
	
	if len(metrics) == 0 {
		t.Errorf("Expected at least one metric but got none")
	}
	
	// Test case 2: Invalid request
	w = httptest.NewRecorder()
	r = httptest.NewRequest("POST", "/metrics", nil)
	router.ServeHTTP(w, r)
	
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d but got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestCreateMetric(t *testing.T) {
	// Setup
	cfg, err := config.LoadConfig("../config/config.json")
	if err != nil {
		t.Fatal(err)
	}
	
db, err := database.Connect(cfg)
	if err != nil {
		t.Fatal(err)
	}
	
db.Close()
	
	router := gin.Default()
	metric_service := metric_service.NewMetricService(db)
	metric_routes.SetupRoutes(router, metric_service)
	
	// Test case 1: Successful create metric
	w := httptest.NewRecorder()
	metricJSON := `{"name":"test-metric","value":10}`
	r := httptest.NewRequest("POST", "/metrics", strings.NewReader(metricJSON))
	r.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, r)
	
	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d but got %d", http.StatusCreated, w.Code)
	}
	
	var metric metric.Metric
	err = json.Unmarshal(w.Body.Bytes(), &metric)
	if err != nil {
		t.Fatal(err)
	}
	
	if metric.Name != "test-metric" || metric.Value != 10 {
		t.Errorf("Expected metric name 'test-metric' and value 10 but got name '%s' and value %d", metric.Name, metric.Value)
	}
	
	// Test case 2: Invalid request body
	w = httptest.NewRecorder()
	metricJSON = `{"name":"test-metric"}`
	r = httptest.NewRequest("POST", "/metrics", strings.NewReader(metricJSON))
	r.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, r)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d but got %d", http.StatusBadRequest, w.Code)
	}
}