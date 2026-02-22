package dbuild

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	_ "github.com/mattn/go-sqlite3"
)

type SqliteBuilder struct {
	baseDir     string
	db          *sql.DB
	err         error
	errLocation string
}

func (s *SqliteBuilder) handleError(err error) {
	_, file, line, _ := runtime.Caller(1)
	s.err = err
	s.errLocation = fmt.Sprintf("%s:%d", file, line)
}

func sqlitePath(baseDir, name string) string {
	return filepath.Join(baseDir, name+".db")
}

// CONN

func (s *SqliteBuilder) File(baseDir string) DBCreationPhase {
	s.baseDir = baseDir
	return s
}

func (s *SqliteBuilder) Memory() InitializationPhase {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		s.handleError(err)
		return s
	}
	s.db = db
	return s
}

// DB CREATION

func (s *SqliteBuilder) UseDB(dbName string) InitializationPhase {
	if s.err != nil {
		return s
	}

	path := sqlitePath(s.baseDir, dbName)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		s.handleError(fmt.Errorf("database file does not exist: %s", path))
		return s
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		s.handleError(err)
		return s
	}

	s.db = db
	return s
}

func (s *SqliteBuilder) CreateAndUseDB(dbName string) InitializationPhase {
	if s.err != nil {
		return s
	}

	path := sqlitePath(s.baseDir, dbName)
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		s.handleError(err)
		return s
	}

	s.db = db
	return s
}

func (s *SqliteBuilder) DropAndCreateDB(dbName string) InitializationPhase {
	if s.err != nil {
		return s
	}

	path := sqlitePath(s.baseDir, dbName)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		s.handleError(fmt.Errorf("failed to remove existing database: %w", err))
		return s
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		s.handleError(err)
		return s
	}

	s.db = db
	return s
}

func (s *SqliteBuilder) CreateAndUseTempDB() InitializationPhase {
	if s.err != nil {
		return s
	}

	name, err := randomDBName()
	if err != nil {
		s.handleError(err)
		return s
	}

	return s.CreateAndUseDB(name)
}

// INIT

func (s *SqliteBuilder) InitializeFromFiles(paths ...string) BuildPhase {
	if s.err != nil {
		return s
	}

	for _, path := range paths {
		bytes, err := os.ReadFile(path)
		if err != nil {
			s.handleError(err)
			return s
		}

		if _, err := s.db.Exec(string(bytes)); err != nil {
			s.handleError(errors.Join(errors.New("Failed executing file '"+path+"'"), err))
			return s
		}
	}

	return s
}

func (s *SqliteBuilder) InitializeFromMigrations(migrationsFolder string) BuildPhase {
	if s.err != nil {
		return s
	}
	paths, err := sqlFilesInOrder(migrationsFolder)
	if err != nil {
		s.handleError(err)
		return s
	}
	return s.InitializeFromFiles(paths...)
}

func (s *SqliteBuilder) NoInitialization() BuildPhase {
	return s
}

// BUILD

func (s *SqliteBuilder) Build() (*sql.DB, error) {
	if s.err != nil {
		return nil, errors.Join(errors.New(s.errLocation), s.err)
	}

	if err := s.db.Ping(); err != nil {
		return nil, err
	}

	return s.db, nil
}
