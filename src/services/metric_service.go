package services

import (
	"database/sql"
	"errors"
	"log"

	"github.com/apex-monitor/apex-monitor/src/models"
	"github.com/apex-monitor/apex-monitor/src/utils"
	"github.com/apex-monitor/apex-monitor/src/db"
)

// MetricService is responsible for handling metric-related operations.
// It encapsulates the business logic for metrics and provides a layer of abstraction between the controllers and the database.
type MetricService struct {
	DB *sql.DB
}

// NewMetricService returns a new instance of the MetricService.
func NewMetricService(db *sql.DB) *MetricService {
	return &MetricService{DB: db}
}

// GetMetrics retrieves a list of metrics from the database.
func (s *MetricService) GetMetrics() ([]*models.Metric, error) {
	query := "SELECT * FROM metrics"
	rows, err := s.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	metrics := make([]*models.Metric, 0)
	for rows.Next() {
		var metric models.Metric
		err = rows.Scan(&metric.ID, &metric.Name, &metric.Value)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, &metric)
	}
	return metrics, nil
}

// GetMetric retrieves a single metric from the database by its ID.
func (s *MetricService) GetMetric(id int) (*models.Metric, error) {
	query := "SELECT * FROM metrics WHERE id = $1"
	row := s.DB.QueryRow(query, id)
	var metric models.Metric
	if err := row.Scan(&metric.ID, &metric.Name, &metric.Value); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.ErrMetricNotFound
		}
		return nil, err
	}
	return &metric, nil
}

// CreateMetric creates a new metric in the database.
func (s *MetricService) CreateMetric(metric *models.Metric) error {
	query := "INSERT INTO metrics (name, value) VALUES ($1, $2) RETURNING id"
	stmt, err := s.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	var id int
	if err := stmt.QueryRow(metric.Name, metric.Value).Scan(&id); err != nil {
		return err
	}
	metric.ID = id
	return nil
}

// UpdateMetric updates an existing metric in the database.
func (s *MetricService) UpdateMetric(metric *models.Metric) error {
	query := "UPDATE metrics SET name = $1, value = $2 WHERE id = $3"
	stmt, err := s.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(metric.Name, metric.Value, metric.ID)
	return err
}

// DeleteMetric deletes a metric from the database by its ID.
func (s *MetricService) DeleteMetric(id int) error {
	query := "DELETE FROM metrics WHERE id = $1"
	stmt, err := s.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	return err
}
