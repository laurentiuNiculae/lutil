package dbuild

import (
	"database/sql"
)

func CreateWith() ConnectionPhase {
	return &DBBuilder{}
}

type DBBuilder struct{}

func (d *DBBuilder) Postgress() PostgressConnectionMethod {
	return &PostgressBuilder{}
}

func (d *DBBuilder) Sqlite() SqliteConnectionMethod {
	return &SqliteBuilder{}
}

func (d *DBBuilder) Mysql() MysqlConnectionMethod {
	return &MysqlBuilder{}
}

type BuildPhase interface {
	Build() (*sql.DB, error)
}

type ConnectionPhase interface {
	Postgress() PostgressConnectionMethod
	Sqlite() SqliteConnectionMethod
	Mysql() MysqlConnectionMethod
}

type MysqlConnectionMethod interface {
	Local(user, password string) DBCreationPhase
	Expert(connStr string) DBCreationPhase
}

type SqliteConnectionMethod interface {
	File(baseDir string) DBCreationPhase
	Memory() InitializationPhase
}

type PostgressConnectionMethod interface {
	Local(user, password string) DBCreationPhase
	Expert(connString string) DBCreationPhase
}

type DBCreationPhase interface {
	DropAndCreateDB(dbName string) InitializationPhase
	UseDB(dbName string) InitializationPhase
	CreateAndUseDB(dbName string) InitializationPhase
	CreateAndUseTempDB() InitializationPhase
}

type InitializationPhase interface {
	InitializeFromFiles(templatePath ...string) BuildPhase
	InitializeFromMigrations(migrationsFolder string) BuildPhase
	NoInitialization() BuildPhase
}

