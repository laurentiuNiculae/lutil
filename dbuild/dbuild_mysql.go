package dbuild

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"

	_ "github.com/go-mysql-org/go-mysql/driver"
)

type MysqlBuilder struct {
	user     string
	password string
	host     string
	port     string
	connStr  string
	db       *sql.DB

	err         error
	errLocation string
}

func (m *MysqlBuilder) handleError(err error) {
	_, file, line, _ := runtime.Caller(1)
	m.err = err
	m.errLocation = fmt.Sprintf("%s:%d", file, line)
}

func MysqlConnectionString(user, password, host, port, dbName string) string {
	return fmt.Sprintf("%s:%s@%s:%s/%s", user, password, host, port, dbName)
}

// CONN

func (m *MysqlBuilder) Local(user, password string) DBCreationPhase {
	m.user = user
	m.password = password
	m.host = "127.0.0.1"
	m.port = "3306"
	return m
}

func (m *MysqlBuilder) Expert(connStr string) DBCreationPhase {
	m.connStr = connStr
	return m
}

// DB CREATION

func tryToConnectToDBMySQL(user, password, host, port, dbName string) (*sql.DB, error) {
	db, err := sql.Open("mysql", MysqlConnectionString(user, password, host, port, dbName))
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func (m *MysqlBuilder) adminDB() (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@%s:%s/", m.user, m.password, m.host, m.port)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func (m *MysqlBuilder) DropAndCreateDB(dbName string) InitializationPhase {
	if m.err != nil {
		return m
	}

	admin, err := m.adminDB()
	if err != nil {
		m.handleError(err)
		return m
	}
	defer admin.Close()

	if _, err = admin.Exec("DROP DATABASE IF EXISTS `" + dbName + "`"); err != nil {
		m.handleError(fmt.Errorf("failed to drop database: %w", err))
		return m
	}

	if _, err = admin.Exec("CREATE DATABASE `" + dbName + "`"); err != nil {
		m.handleError(fmt.Errorf("failed to create database: %w", err))
		return m
	}

	db, err := tryToConnectToDBMySQL(m.user, m.password, m.host, m.port, dbName)
	if err != nil {
		m.handleError(err)
		return m
	}

	m.db = db
	return m
}

func (m *MysqlBuilder) UseDB(dbName string) InitializationPhase {
	if m.err != nil {
		return m
	}

	db, err := tryToConnectToDBMySQL(m.user, m.password, m.host, m.port, dbName)
	if err != nil {
		m.handleError(err)
		return m
	}

	m.db = db
	return m
}

func (m *MysqlBuilder) CreateAndUseDB(dbName string) InitializationPhase {
	if m.err != nil {
		return m
	}

	db, err := tryToConnectToDBMySQL(m.user, m.password, m.host, m.port, dbName)
	if err == nil {
		m.db = db
		return m
	}

	admin, err := m.adminDB()
	if err != nil {
		m.handleError(err)
		return m
	}
	defer admin.Close()

	if _, err = admin.Exec("CREATE DATABASE `" + dbName + "`"); err != nil {
		m.handleError(err)
		return m
	}

	db, err = tryToConnectToDBMySQL(m.user, m.password, m.host, m.port, dbName)
	if err != nil {
		m.handleError(err)
		return m
	}

	m.db = db
	return m
}

func (m *MysqlBuilder) CreateAndUseTempDB() InitializationPhase {
	if m.err != nil {
		return m
	}

	name, err := randomDBName()
	if err != nil {
		m.handleError(err)
		return m
	}

	return m.CreateAndUseDB(name)
}

// INIT

func (m *MysqlBuilder) InitializeFromFiles(paths ...string) BuildPhase {
	if m.err != nil {
		return m
	}

	for _, path := range paths {
		bytes, err := os.ReadFile(path)
		if err != nil {
			m.handleError(err)
			return m
		}

		if _, err := m.db.Exec(string(bytes)); err != nil {
			m.handleError(errors.Join(errors.New("Failed executing file '"+path+"'"), err))
			return m
		}
	}

	return m
}

func (m *MysqlBuilder) InitializeFromMigrations(migrationsFolder string) BuildPhase {
	if m.err != nil {
		return m
	}

	paths, err := sqlFilesInOrder(migrationsFolder)
	if err != nil {
		m.handleError(err)
		return m
	}

	return m.InitializeFromFiles(paths...)
}

func (m *MysqlBuilder) NoInitialization() BuildPhase {
	return m
}

// BUILD

func (m *MysqlBuilder) Build() (*sql.DB, error) {
	if m.err != nil {
		return nil, errors.Join(errors.New(m.errLocation), m.err)
	}

	return m.db, nil
}
