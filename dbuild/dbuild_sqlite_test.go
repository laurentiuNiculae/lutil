package dbuild

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemory(t *testing.T) {
	t.Log("opening in-memory SQLite database")
	db, err := CreateWith().Sqlite().Memory().NoInitialization().Build()
	if err != nil {
		t.Fatalf("Memory().NoInitialization().Build() returned error: %v", err)
	}
	defer db.Close()
	t.Log("pinging database")
	if err := db.Ping(); err != nil {
		t.Fatalf("db.Ping() failed: %v", err)
	}
	t.Log("ok")
}

func TestMemoryInitializeFromFiles(t *testing.T) {
	sql := "CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT);"
	t.Logf("writing SQL file: %s", sql)
	sqlFile := writeTempSQL(t, sql)
	t.Logf("SQL file: %s", sqlFile)

	t.Log("building in-memory DB with file initialization")
	db, err := CreateWith().Sqlite().Memory().InitializeFromFiles(sqlFile).Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer db.Close()

	t.Log("inserting row to verify table exists")
	if _, err := db.Exec("INSERT INTO test (name) VALUES ('hello')"); err != nil {
		t.Fatalf("INSERT failed — table likely not created: %v", err)
	}
	t.Log("ok")
}

func TestInitializeFromFilesMultiple(t *testing.T) {
	f1 := writeTempSQL(t, "CREATE TABLE a (id INTEGER);")
	f2 := writeTempSQL(t, "CREATE TABLE b (id INTEGER);")
	t.Logf("SQL files: %s, %s", f1, f2)

	t.Log("building in-memory DB with two initialization files")
	db, err := CreateWith().Sqlite().Memory().InitializeFromFiles(f1, f2).Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer db.Close()

	t.Log("inserting into table a")
	if _, err := db.Exec("INSERT INTO a (id) VALUES (1)"); err != nil {
		t.Fatalf("INSERT into table a failed: %v", err)
	}
	t.Log("inserting into table b")
	if _, err := db.Exec("INSERT INTO b (id) VALUES (1)"); err != nil {
		t.Fatalf("INSERT into table b failed: %v", err)
	}
	t.Log("ok")
}

func TestInitializeFromFilesNotFound(t *testing.T) {
	path := "/nonexistent/path/schema.sql"
	t.Logf("attempting to initialize from non-existent file: %s", path)
	_, err := CreateWith().Sqlite().Memory().InitializeFromFiles(path).Build()
	if err == nil {
		t.Fatal("expected error for missing SQL file, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestInitializeFromFilesBadSQL(t *testing.T) {
	sql := "THIS IS NOT VALID SQL !!!;"
	t.Logf("writing bad SQL file: %s", sql)
	sqlFile := writeTempSQL(t, sql)

	t.Log("attempting to build with invalid SQL")
	_, err := CreateWith().Sqlite().Memory().InitializeFromFiles(sqlFile).Build()
	if err == nil {
		t.Fatal("expected error for bad SQL, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestInitializeFromMigrations(t *testing.T) {
	dir := t.TempDir()
	writeTempSQLNamed(t, dir, "001_create.sql", "CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT);")
	writeTempSQLNamed(t, dir, "002_seed.sql", "INSERT INTO users (name) VALUES ('alice');")
	t.Logf("migrations folder: %s", dir)

	db, err := CreateWith().Sqlite().Memory().InitializeFromMigrations(dir).Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer db.Close()

	var name string
	if err := db.QueryRow("SELECT name FROM users WHERE id = 1").Scan(&name); err != nil {
		t.Fatalf("expected seeded row, got error: %v", err)
	}
	t.Logf("seeded row: name=%s", name)
	if name != "alice" {
		t.Fatalf("expected 'alice', got %q", name)
	}
	t.Log("ok")
}

func TestInitializeFromMigrationsOrder(t *testing.T) {
	dir := t.TempDir()

	writeTempSQLNamed(t, dir, "001_table.sql", "CREATE TABLE log (msg TEXT);")
	writeTempSQLNamed(t, dir, "002_insert.sql", "INSERT INTO log (msg) VALUES ('ok');")
	t.Logf("migrations folder: %s", dir)

	db, err := CreateWith().Sqlite().Memory().InitializeFromMigrations(dir).Build()
	if err != nil {
		t.Fatalf("migrations ran out of order or failed: %v", err)
	}
	defer db.Close()
	t.Log("ok")
}

func TestInitializeFromMigrationsEmptyFolder(t *testing.T) {
	dir := t.TempDir()
	t.Logf("empty migrations folder: %s", dir)

	_, err := CreateWith().Sqlite().Memory().InitializeFromMigrations(dir).Build()
	if err == nil {
		t.Fatal("expected error for empty migrations folder, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestInitializeFromMigrationsFolderNotFound(t *testing.T) {
	t.Log("attempting migrations from non-existent folder")
	_, err := CreateWith().Sqlite().Memory().InitializeFromMigrations("/nonexistent/migrations").Build()
	if err == nil {
		t.Fatal("expected error for missing folder, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestFileCreateAndUseDB(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)

	t.Log("creating mydb.db")
	db, err := CreateWith().Sqlite().File(dir).CreateAndUseDB("mydb").NoInitialization().Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer db.Close()

	path := filepath.Join(dir, "mydb.db")
	t.Logf("checking file exists: %s", path)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("expected database file to exist at %s", path)
	}
	t.Log("ok")
}

func TestFileUseDBExists(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)

	t.Log("creating existing.db via CreateAndUseDB")
	setup, err := CreateWith().Sqlite().File(dir).CreateAndUseDB("existing").NoInitialization().Build()
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	setup.Close()
	t.Log("setup db closed")

	t.Log("reopening existing.db via UseDB")
	db, err := CreateWith().Sqlite().File(dir).UseDB("existing").NoInitialization().Build()
	if err != nil {
		t.Fatalf("unexpected error opening existing DB: %v", err)
	}
	defer db.Close()

	t.Log("pinging database")
	if err := db.Ping(); err != nil {
		t.Fatalf("db.Ping() failed: %v", err)
	}
	t.Log("ok")
}

func TestFileUseDBNotExists(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)
	t.Log("attempting UseDB on non-existent file ghost.db")

	_, err := CreateWith().Sqlite().File(dir).UseDB("ghost").NoInitialization().Build()
	if err == nil {
		t.Fatal("expected error for missing database file, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestFileDropAndCreateDB(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)

	t.Log("creating initial mydb.db with old_table")
	db1, err := CreateWith().Sqlite().File(dir).CreateAndUseDB("mydb").NoInitialization().Build()
	if err != nil {
		t.Fatalf("initial create failed: %v", err)
	}
	if _, err := db1.Exec("CREATE TABLE old_table (id INTEGER)"); err != nil {
		t.Fatalf("CREATE TABLE failed: %v", err)
	}
	db1.Close()
	t.Log("initial db closed")

	t.Log("recreating mydb.db via DropAndCreateDB")
	db2, err := CreateWith().Sqlite().File(dir).DropAndCreateDB("mydb").NoInitialization().Build()
	if err != nil {
		t.Fatalf("recreate failed: %v", err)
	}
	defer db2.Close()

	t.Log("verifying old_table does not exist")
	if _, err := db2.Exec("SELECT * FROM old_table"); err == nil {
		t.Fatal("expected old_table to be absent after recreate, but it exists")
	} else {
		t.Logf("old_table correctly absent: %v", err)
	}

	path := filepath.Join(dir, "mydb.db")
	t.Logf("checking file still exists: %s", path)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("expected database file to exist at %s", path)
	}
	t.Log("ok")
}

func TestFileDropAndCreateDBNoExisting(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)
	t.Log("calling DropAndCreateDB when fresh.db does not exist")

	db, err := CreateWith().Sqlite().File(dir).DropAndCreateDB("fresh").NoInitialization().Build()
	if err != nil {
		t.Fatalf("unexpected error when recreating non-existent db: %v", err)
	}
	defer db.Close()
	t.Log("ok")
}

func TestCreateAndUseTempDB(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)

	t.Log("creating first temp DB")
	db1, err := CreateWith().Sqlite().File(dir).CreateAndUseTempDB().NoInitialization().Build()
	if err != nil {
		t.Fatalf("first temp DB failed: %v", err)
	}
	defer db1.Close()

	t.Log("creating second temp DB")
	db2, err := CreateWith().Sqlite().File(dir).CreateAndUseTempDB().NoInitialization().Build()
	if err != nil {
		t.Fatalf("second temp DB failed: %v", err)
	}
	defer db2.Close()

	t.Log("pinging both databases")
	if err := db1.Ping(); err != nil {
		t.Fatalf("db1.Ping() failed: %v", err)
	}
	if err := db2.Ping(); err != nil {
		t.Fatalf("db2.Ping() failed: %v", err)
	}

	files, _ := filepath.Glob(filepath.Join(dir, "tmp_*.db"))
	t.Logf("temp DB files created: %v", files)
	t.Log("ok")
}

func TestErrorPropagation(t *testing.T) {
	dir := t.TempDir()
	sqlFile := writeTempSQL(t, "CREATE TABLE should_not_run (id INTEGER);")
	t.Logf("temp dir: %s, SQL file: %s", dir, sqlFile)
	t.Log("triggering error via UseDB(ghost), then chaining InitializeFromFiles")

	_, err := CreateWith().Sqlite().File(dir).UseDB("ghost").InitializeFromFiles(sqlFile).Build()
	if err == nil {
		t.Fatal("expected error to propagate through the chain, got nil")
	}
	t.Logf("error propagated correctly: %v", err)
}

func TestBuildReturnsErrorWithErrSet(t *testing.T) {
	dir := t.TempDir()
	t.Logf("temp dir: %s", dir)
	t.Log("triggering error via UseDB(missing), then calling Build via NoInitialization")

	_, err := CreateWith().Sqlite().File(dir).UseDB("missing").NoInitialization().Build()
	if err == nil {
		t.Fatal("expected Build() to return error, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func writeTempSQL(t *testing.T, sql string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "*.sql")
	if err != nil {
		t.Fatalf("failed to create temp SQL file: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString(sql); err != nil {
		t.Fatalf("failed to write SQL file: %v", err)
	}
	return f.Name()
}

func writeTempSQLNamed(t *testing.T, dir, name, sql string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(sql), 0644); err != nil {
		t.Fatalf("failed to write SQL file %s: %v", path, err)
	}
}
