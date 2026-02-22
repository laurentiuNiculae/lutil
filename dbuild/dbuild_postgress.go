package dbuild

import (
	"fmt"
	"runtime"
	"context"
	"os"
	"errors"
	"time"
	"database/sql"
	_ "github.com/lib/pq"
)

type PostgressBuilder struct {
	user     string
	password string
	port     string
	connStr  string
	db       *sql.DB

	err         error
	errLocation string
}

// CONN

func (p *PostgressBuilder) Local(user, password string) DBCreationPhase {
	p.user = user
	p.password = password
	p.port = "5432"

	return p
}

func (p *PostgressBuilder) Expert(connStr string) DBCreationPhase {
	return p
}

func PostgressConnectionString(user, password, port, dbName string) string {
	return fmt.Sprintf("postgres://%v:%v@localhost:%v/%v?sslmode=disable", user, password, port, dbName)
}

func PostgressDefaultConnectionString(user, password, port string) string {
	return PostgressConnectionString(user, password, port, "template1")
}

// DB CREATION
func (p *PostgressBuilder) handleError(err error) {
	_, file, line, _ := runtime.Caller(1)
	p.err = err
	p.errLocation = fmt.Sprintf("%s:%d", file, line)
}

func tryToConnectToDBPG(user, password, port, dbName string) (*sql.DB, error) {
	db, err := sql.Open("postgres", PostgressConnectionString(user, password, port, dbName))
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func (p *PostgressBuilder) DropAndCreateDB(dbName string) InitializationPhase {
	if p.err != nil {
		return p
	}

	adminDB, err := sql.Open("postgres", PostgressConnectionString(p.user, p.password, p.port, "postgres"))
	if err != nil {
		p.handleError(err)
		return p
	}
	defer adminDB.Close()

	// Terminate any existing connections to the database to ensure DROP works
	_, err = adminDB.Exec(`
		SELECT pg_terminate_backend(pid)
		FROM pg_stat_activity
		WHERE datname = $1 AND pid <> pg_backend_pid()
	`, dbName)
	if err != nil {
		// Log error but try to proceed? No, better to fail if we can't clear connections.
		// However, if the DB doesn't exist, this might work or return valid 0 rows.
		// It's safe to ignore "database doesn't exist" error here, but pg_terminate_backend works on pg_stat_activity which always exists.
		p.handleError(fmt.Errorf("failed to terminate connections: %w", err))
		return p
	}

	_, err = adminDB.Exec(`DROP DATABASE IF EXISTS "` + dbName + `"`)
	if err != nil {
		p.handleError(fmt.Errorf("failed to drop database: %w", err))
		return p
	}

	_, err = adminDB.Exec(`CREATE DATABASE "` + dbName + `"`)
	if err != nil {
		p.handleError(fmt.Errorf("failed to create database: %w", err))
		return p
	}

	db, err := tryToConnectToDBPG(p.user, p.password, p.port, dbName)
	if err != nil {
		p.handleError(err)
		return p
	}

	p.db = db

	return p
}

func (p *PostgressBuilder) UseDB(dbName string) InitializationPhase {
	if p.err != nil {
		return p
	}

	db, err := sql.Open("postgres", PostgressConnectionString(p.user, p.password, p.port, dbName))
	if err != nil {
		p.handleError(err)
		return p
	}

	p.db = db

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	err = p.db.PingContext(ctx)
	if err != nil {
		p.handleError(err)
		return p
	}

	return p
}

func (p *PostgressBuilder) CreateAndUseDB(dbName string) InitializationPhase {
	if p.err != nil {
		return p
	}

	db, err := tryToConnectToDBPG(p.user, p.password, p.port, dbName)
	if err == nil {
		p.db = db
		return p
	}

	adminDB, err := sql.Open("postgres", PostgressConnectionString(p.user, p.password, p.port, "postgres"))
	if err != nil {
		p.handleError(err)
		return p
	}
	defer adminDB.Close()

	_, err = adminDB.Exec(`CREATE DATABASE "` + dbName + `"`)
	if err != nil {
		p.handleError(err)
		return p
	}

	db, err = tryToConnectToDBPG(p.user, p.password, p.port, dbName)
	if err == nil {
		p.db = db
		return p
	}

	p.handleError(err)

	return p
}

func (p *PostgressBuilder) CreateAndUseTempDB() InitializationPhase {
	if p.err != nil {
		return p
	}

	name, err := randomDBName()
	if err != nil {
		p.handleError(err)
		return p
	}

	return p.CreateAndUseDB(name)
}

// INIT

func (p *PostgressBuilder) InitializeFromFiles(paths ...string) BuildPhase {
	if p.err != nil {
		return p
	}

	for _, path := range paths {
		bytes, err := os.ReadFile(path)
		if err != nil {
			p.handleError(err)
			return p
		}

		if _, err := p.db.Exec(string(bytes)); err != nil {
			p.handleError(errors.Join(errors.New("Failed executing file '"+path+"'"), err))
			return p
		}
	}

	return p
}

func (p *PostgressBuilder) InitializeFromMigrations(migrationsFolder string) BuildPhase {
	if p.err != nil {
		return p
	}
	paths, err := sqlFilesInOrder(migrationsFolder)
	if err != nil {
		p.handleError(err)
		return p
	}
	return p.InitializeFromFiles(paths...)
}

func (p *PostgressBuilder) NoInitialization() BuildPhase {
	if p.err != nil {
		return p
	}
	return p
}

// BUILD

func (p *PostgressBuilder) Build() (*sql.DB, error) {
	if p.err != nil {
		return nil, errors.Join(errors.New(p.errLocation), p.err)
	}

	return p.db, nil
}