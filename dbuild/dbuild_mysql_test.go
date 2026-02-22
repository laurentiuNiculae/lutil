package dbuild

import (
	"fmt"
	"os"
	"testing"
)

// --- helpers ---

func mysqlUser() string {
	if u := os.Getenv("MYSQL_TEST_USER"); u != "" {
		return u
	}
	return "root"
}

func mysqlPassword() string {
	return os.Getenv("MYSQL_TEST_PASSWORD")
}

func skipIfMysqlUnavailable(t *testing.T) {
	t.Helper()
	m := &MysqlBuilder{user: mysqlUser(), password: mysqlPassword(), host: "127.0.0.1", port: "3306"}
	admin, err := m.adminDB()
	if err != nil {
		t.Skipf("MySQL not available at 127.0.0.1:3306: %v", err)
	}
	admin.Close()
}

func dropMysqlDB(t *testing.T, name string) {
	t.Helper()
	m := &MysqlBuilder{user: mysqlUser(), password: mysqlPassword(), host: "127.0.0.1", port: "3306"}
	admin, err := m.adminDB()
	if err != nil {
		return
	}
	defer admin.Close()
	admin.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", name))
}

func mysqlCurrentDB(t *testing.T, b interface{ Build() (*sql.DB, error) }) (db *sql.DB, name string) {
	t.Helper()
	var err error
	db, err = b.Build()
	if err != nil {
		t.Fatalf("Build() failed: %v", err)
	}
	if err := db.QueryRow("SELECT DATABASE()").Scan(&name); err != nil {
		t.Fatalf("failed to get current DB name: %v", err)
	}
	return db, name
}

// --- tests ---

func TestMysqlLocalConnect(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_connect"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })
	t.Logf("creating MySQL database: %s", dbName)

	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).NoInitialization().Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer db.Close()

	t.Log("pinging database")
	if err := db.Ping(); err != nil {
		t.Fatalf("db.Ping() failed: %v", err)
	}
	t.Log("ok")
}

func TestMysqlInitializeFromFiles(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_from_files"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	sql := "CREATE TABLE test (id INT, name VARCHAR(255));"
	t.Logf("writing SQL file: %s", sql)
	sqlFile := writeTempSQL(t, sql)
	t.Logf("SQL file: %s", sqlFile)

	t.Log("building MySQL DB with file initialization")
	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromFiles(sqlFile).Build()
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

func TestMysqlInitializeFromFilesMultiple(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_from_files_multi"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	f1 := writeTempSQL(t, "CREATE TABLE a (id INT);")
	f2 := writeTempSQL(t, "CREATE TABLE b (id INT);")
	t.Logf("SQL files: %s, %s", f1, f2)

	t.Log("building MySQL DB with two initialization files")
	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromFiles(f1, f2).Build()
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

func TestMysqlInitializeFromFilesNotFound(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_file_notfound"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	path := "/nonexistent/path/schema.sql"
	t.Logf("attempting to initialize from non-existent file: %s", path)

	_, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromFiles(path).Build()
	if err == nil {
		t.Fatal("expected error for missing SQL file, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestMysqlInitializeFromFilesBadSQL(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_bad_sql"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	sql := "THIS IS NOT VALID SQL !!!;"
	t.Logf("writing bad SQL file: %s", sql)
	sqlFile := writeTempSQL(t, sql)

	t.Log("attempting to build with invalid SQL")
	_, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromFiles(sqlFile).Build()
	if err == nil {
		t.Fatal("expected error for bad SQL, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestMysqlInitializeFromMigrations(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_migrations"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	dir := t.TempDir()
	writeTempSQLNamed(t, dir, "001_create.sql", "CREATE TABLE users (id INT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(255));")
	writeTempSQLNamed(t, dir, "002_seed.sql", "INSERT INTO users (name) VALUES ('alice');")
	t.Logf("migrations folder: %s", dir)

	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromMigrations(dir).Build()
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

func TestMysqlInitializeFromMigrationsOrder(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_migrations_order"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	dir := t.TempDir()
	writeTempSQLNamed(t, dir, "001_table.sql", "CREATE TABLE log (msg VARCHAR(255));")
	writeTempSQLNamed(t, dir, "002_insert.sql", "INSERT INTO log (msg) VALUES ('ok');")
	t.Logf("migrations folder: %s", dir)

	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromMigrations(dir).Build()
	if err != nil {
		t.Fatalf("migrations ran out of order or failed: %v", err)
	}
	defer db.Close()
	t.Log("ok")
}

func TestMysqlInitializeFromMigrationsEmptyFolder(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_migrations_empty"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	dir := t.TempDir()
	t.Logf("empty migrations folder: %s", dir)

	_, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromMigrations(dir).Build()
	if err == nil {
		t.Fatal("expected error for empty migrations folder, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestMysqlInitializeFromMigrationsFolderNotFound(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_migrations_nodir"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	t.Log("attempting migrations from non-existent folder")
	_, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).InitializeFromMigrations("/nonexistent/migrations").Build()
	if err == nil {
		t.Fatal("expected error for missing folder, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestMysqlCreateAndUseDB(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_create_use"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })
	t.Logf("creating MySQL database: %s", dbName)

	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).NoInitialization().Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer db.Close()

	t.Log("pinging database")
	if err := db.Ping(); err != nil {
		t.Fatalf("db.Ping() failed: %v", err)
	}
	t.Log("ok")
}

func TestMysqlUseDB(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_use_db"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	t.Logf("creating %s via CreateAndUseDB", dbName)
	setup, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).NoInitialization().Build()
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	setup.Close()
	t.Log("setup db closed")

	t.Logf("reopening %s via UseDB", dbName)
	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).UseDB(dbName).NoInitialization().Build()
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

func TestMysqlUseDBNotExists(t *testing.T) {
	skipIfMysqlUnavailable(t)

	t.Log("attempting UseDB on non-existent database")
	_, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).UseDB("lutil_ghost_db_does_not_exist").NoInitialization().Build()
	if err == nil {
		t.Fatal("expected error for missing database, got nil")
	}
	t.Logf("got expected error: %v", err)
}

func TestMysqlDropAndCreateDB(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_drop_create"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })

	t.Logf("creating initial %s with old_table", dbName)
	db1, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseDB(dbName).NoInitialization().Build()
	if err != nil {
		t.Fatalf("initial create failed: %v", err)
	}
	if _, err := db1.Exec("CREATE TABLE old_table (id INT)"); err != nil {
		t.Fatalf("CREATE TABLE failed: %v", err)
	}
	db1.Close()
	t.Log("initial db closed")

	t.Logf("recreating %s via DropAndCreateDB", dbName)
	db2, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).DropAndCreateDB(dbName).NoInitialization().Build()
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
	t.Log("ok")
}

func TestMysqlDropAndCreateDBNoExisting(t *testing.T) {
	skipIfMysqlUnavailable(t)

	const dbName = "lutil_test_drop_create_fresh"
	t.Cleanup(func() { dropMysqlDB(t, dbName) })
	t.Logf("calling DropAndCreateDB when %s does not exist", dbName)

	db, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).DropAndCreateDB(dbName).NoInitialization().Build()
	if err != nil {
		t.Fatalf("unexpected error when recreating non-existent db: %v", err)
	}
	defer db.Close()
	t.Log("ok")
}

func TestMysqlCreateAndUseTempDB(t *testing.T) {
	skipIfMysqlUnavailable(t)

	t.Log("creating first temp MySQL database")
	db1, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseTempDB().NoInitialization().Build()
	if err != nil {
		t.Fatalf("first temp DB failed: %v", err)
	}
	defer db1.Close()

	var name1 string
	if err := db1.QueryRow("SELECT DATABASE()").Scan(&name1); err != nil {
		t.Fatalf("failed to get first DB name: %v", err)
	}
	t.Logf("first temp DB: %s", name1)
	t.Cleanup(func() { dropMysqlDB(t, name1) })

	t.Log("creating second temp MySQL database")
	db2, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).CreateAndUseTempDB().NoInitialization().Build()
	if err != nil {
		t.Fatalf("second temp DB failed: %v", err)
	}
	defer db2.Close()

	var name2 string
	if err := db2.QueryRow("SELECT DATABASE()").Scan(&name2); err != nil {
		t.Fatalf("failed to get second DB name: %v", err)
	}
	t.Logf("second temp DB: %s", name2)
	t.Cleanup(func() { dropMysqlDB(t, name2) })

	if name1 == name2 {
		t.Fatalf("expected different temp DB names, both got %q", name1)
	}

	t.Log("pinging both databases")
	if err := db1.Ping(); err != nil {
		t.Fatalf("db1.Ping() failed: %v", err)
	}
	if err := db2.Ping(); err != nil {
		t.Fatalf("db2.Ping() failed: %v", err)
	}
	t.Log("ok")
}

func TestMysqlErrorPropagation(t *testing.T) {
	skipIfMysqlUnavailable(t)

	sqlFile := writeTempSQL(t, "CREATE TABLE should_not_run (id INT);")
	t.Logf("SQL file: %s", sqlFile)
	t.Log("triggering error via UseDB(nonexistent), then chaining InitializeFromFiles")

	_, err := CreateWith().Mysql().Local(mysqlUser(), mysqlPassword()).UseDB("lutil_ghost_db_does_not_exist").InitializeFromFiles(sqlFile).Build()
	if err == nil {
		t.Fatal("expected error to propagate through the chain, got nil")
	}
	t.Logf("error propagated correctly: %v", err)
}
