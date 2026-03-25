package controllers

import (
	"github.com/gin-gonic/gin"
	"apex-monitor/src/models"
	"apex-monitor/src/services"
	"apex-monitor/src/utils"
	"net/http"
)

// MetricController handles metric-related operations
type MetricController struct {
	metricService services.MetricService
}

// NewMetricController returns a new instance of MetricController
func NewMetricController(metricService services.MetricService) *MetricController {
	return &MetricController{metricService: metricService}
}

// GetMetrics retrieves a list of metrics
// @Summary Get Metrics
// @Produce json
// @Success 200 {array} models.Metric
// @Failure 500 {object} utils.Error
// @Router /metrics [get]
func (mc *MetricController) GetMetrics(c *gin.Context) {
	metrics, err := mc.metricService.GetMetrics()
	if err != nil {
		utils.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, metrics)
}

// GetMetric retrieves a single metric by ID
// @Summary Get Metric
// @Produce json
// @Param id path string true "Metric ID"
// @Success 200 {object} models.Metric
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /metrics/{id} [get]
func (mc *MetricController) GetMetric(c *gin.Context) {
	id := c.Param("id")
	metric, err := mc.metricService.GetMetric(id)
	if err != nil {
		utils.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, metric)
}

// CreateMetric creates a new metric
// @Summary Create Metric
// @Produce json
// @Param metric body models.Metric true "Metric data"
// @Success 201 {object} models.Metric
// @Failure 400 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /metrics [post]
func (mc *MetricController) CreateMetric(c *gin.Context) {
	var metric models.Metric
	if err := c.ShouldBindJSON(&metric); err != nil {
		utils.HandleError(c, err)
		return
	}
	newMetric, err := mc.metricService.CreateMetric(metric)
	if err != nil {
		utils.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, newMetric)
}

// UpdateMetric updates an existing metric
// @Summary Update Metric
// @Produce json
// @Param id path string true "Metric ID"
// @Param metric body models.Metric true "Metric data"
// @Success 200 {object} models.Metric
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /metrics/{id} [put]
func (mc *MetricController) UpdateMetric(c *gin.Context) {
	id := c.Param("id")
	var metric models.Metric
	if err := c.ShouldBindJSON(&metric); err != nil {
		utils.HandleError(c, err)
		return
	}
	updatedMetric, err := mc.metricService.UpdateMetric(id, metric)
	if err != nil {
		utils.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, updatedMetric)
}

// DeleteMetric deletes a metric by ID
// @Summary Delete Metric
// @Produce json
// @Param id path string true "Metric ID"
// @Success 204
// @Failure 404 {object} utils.Error
// @Failure 500 {object} utils.Error
// @Router /metrics/{id} [delete]
func (mc *MetricController) DeleteMetric(c *gin.Context) {
	id := c.Param("id")
	if err := mc.metricService.DeleteMetric(id); err != nil {
		utils.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}