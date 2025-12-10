package db

import (
	"database/sql"
	"fmt"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type MySQLConnection struct {
	params     config.MySQLConfig
	logger     logger.ILogger
	Connection *sql.DB
}

var conn *sql.DB
var dbErr error

func NewMySQLConnection(params config.MySQLConfig, logger logger.ILogger) (IMysqlConnection, error) {
	if conn != nil {
		return &MySQLConnection{
			Connection: conn,
		}, nil
	}

	conn, dbErr = sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
		params.User,
		params.Password,
		params.Host,
		params.Port,
		params.Name))

	if dbErr != nil {
		logger.Error("failed to create new mysql connection: ", dbErr)
		return nil, dbErr
	}

	return &MySQLConnection{
		Connection: conn,
	}, nil
}

type IMysqlConnection interface {
	Close() error
	PingMySQL(timeout time.Duration) error
}

func (m *MySQLConnection) Close() error {
	if m.Connection != nil {
		return m.Connection.Close()
	}
	return nil
}

func (m *MySQLConnection) PingMySQL(timeout time.Duration) error {
	done := make(chan error, 1)

	go func() {
		done <- m.Connection.Ping()
	}()

	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		return fmt.Errorf("MySQL ping timed out after %v", timeout)
	}
}
