package components

import (
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"log"
	"net/http"
	"src/models/metric"
	"src/utils/logger"
)

// Dashboard represents the dashboard component
// It contains methods to handle dashboard-related operations
type Dashboard struct{}

// NewDashboard returns a new instance of the dashboard component
func NewDashboard() *Dashboard {
	return &Dashboard{}
}

// Index handles the dashboard index page
func (d *Dashboard) Index(c *gin.Context) {
	// Retrieve metrics from the database
	metrics, err := metric.GetAllMetrics()
	if err != nil {
		logger.LogError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve metrics"})
		return
	}

	// Render the dashboard template
	c.HTML(http.StatusOK, "dashboard", gin.H{"metrics": metrics})
}

// GetMetric handles the retrieval of a specific metric
func (d *Dashboard) GetMetric(c *gin.Context) {
	// Validate the metric ID
	metricID := c.Param("metricID")
	if metricID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metric ID"})
		return
	}

	// Retrieve the metric from the database
	metric, err := metric.GetMetric(metricID)
	if err != nil {
		logger.LogError(err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Metric not found"})
		return
	}

	// Return the metric as JSON
	c.JSON(http.StatusOK, metric)
}