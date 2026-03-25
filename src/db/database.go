package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"github.com/apex-monitor/src/utils/config"
)

// DatabaseConfig holds database connection settings.
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

// NewDatabaseConfig returns a new DatabaseConfig instance.
func NewDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{}
}

// Connect establishes a connection to the database.
func (c *DatabaseConfig) Connect() (*sql.DB, error) {
	cfg, err := config.GetConfig()
	if err != nil {
		return nil, err
	}
	c.Host = cfg.Database.Host
	c.Port = cfg.Database.Port
	c.User = cfg.Database.User
	c.Password = cfg.Database.Password
	c.Name = cfg.Database.Name
	
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Password, c.Name)
	
	log.Println("Connecting to database...")
	
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	
	if err := db.Ping(); err != nil {
		return nil, err
	}
	
	log.Println("Connected to database.")
	
	return db, nil
}

// Query executes a SQL query and returns the results.
func (c *DatabaseConfig) Query(db *sql.DB, query string, args ...interface{}) (*sql.Rows, error) {
	stmt, err := db.Prepare(query)
	if err != nil {
		return nil, err
	}
	
	defer stmt.Close()
	
	rows, err := stmt.Query(args...)
	if err != nil {
		return nil, err
	}
	
	return rows, nil
}
