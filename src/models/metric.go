package models

import (
	"database/sql"
	"errors"
	"time"
)

// Metric represents a metric data point
//
// @Description Metric data point
type Metric struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}

// NewMetric creates a new metric data point
//
// @Description Create a new metric data point
// @Param name string
// @Param value float64
// @Return *Metric
func NewMetric(name string, value float64) *Metric {
	return &Metric{
		ID:        "",
		Name:      name,
		Value:     value,
		Timestamp: time.Now(),
	}
}

// MetricRepository represents a repository for metric data points
//
// @Description Metric data point repository
type MetricRepository struct {
	db *sql.DB
}

// NewMetricRepository creates a new metric repository
//
// @Description Create a new metric repository
// @Param db *sql.DB
// @Return *MetricRepository
func NewMetricRepository(db *sql.DB) *MetricRepository {
	return &MetricRepository{
		db: db,
	}
}

// GetAllMetrics retrieves all metric data points from the database
//
// @Description Get all metric data points
// @Return []*Metric
// @Error error
func (mr *MetricRepository) GetAllMetrics() ([]*Metric, error) {
	rows, err := mr.db.Query("SELECT id, name, value, timestamp FROM metrics")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []*Metric
	for rows.Next() {
		var metric Metric
		err := rows.Scan(&metric.ID, &metric.Name, &metric.Value, &metric.Timestamp)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, &metric)
	}

	return metrics, nil
}

// GetMetric retrieves a metric data point by ID from the database
//
// @Description Get a metric data point by ID
// @Param id string
// @Return *Metric
// @Error error
func (mr *MetricRepository) GetMetric(id string) (*Metric, error) {
	row := mr.db.QueryRow("SELECT id, name, value, timestamp FROM metrics WHERE id = $1", id)
	var metric Metric
	err := row.Scan(&metric.ID, &metric.Name, &metric.Value, &metric.Timestamp)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("metric not found")
		}
		return nil, err
	}

	return &metric, nil
}

// CreateMetric creates a new metric data point in the database
//
// @Description Create a new metric data point
// @Param metric *Metric
// @Return *Metric
// @Error error
func (mr *MetricRepository) CreateMetric(metric *Metric) (*Metric, error) {
	result, err := mr.db.Exec("INSERT INTO metrics (name, value, timestamp) VALUES ($1, $2, $3) RETURNING id", metric.Name, metric.Value, metric.Timestamp)
	if err != nil {
		return nil, err
	}
	metricID, err := result.String()
	if err != nil {
		return nil, err
	}
	metric.ID = metricID

	return metric, nil
}

// UpdateMetric updates a metric data point in the database
//
// @Description Update a metric data point
// @Param id string
// @Param metric *Metric
// @Return *Metric
// @Error error
func (mr *MetricRepository) UpdateMetric(id string, metric *Metric) (*Metric, error) {
	result, err := mr.db.Exec("UPDATE metrics SET name = $1, value = $2, timestamp = $3 WHERE id = $4", metric.Name, metric.Value, metric.Timestamp, id)
	if err != nil {
		return nil, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, errors.New("metric not found")
	}

	return metric, nil
}

// DeleteMetric deletes a metric data point from the database
//
// @Description Delete a metric data point
// @Param id string
// @Return bool
// @Error error
func (mr *MetricRepository) DeleteMetric(id string) (bool, error) {
	result, err := mr.db.Exec("DELETE FROM metrics WHERE id = $1", id)
	if err != nil {
		return false, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if rowsAffected == 0 {
		return false, errors.New("metric not found")
	}

	return true, nil
}