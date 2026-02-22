package dbuild

import (
	"database/sql"
	"fmt"
)

func PostgressPrintTables(db *sql.DB) {
	rows, err := db.Query("SELECT tablename FROM pg_catalog.pg_tables WHERE tablename NOT LIKE '%pg_%' AND tablename NOT LIKE '%sql_%' ")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			panic(err)
		}

		fmt.Println(tableName)
	}

}

func PostgressDropDB(db *sql.DB, name string) error {
	_, err := db.Exec(`DROP DATABASE IF EXISTS "` + name + `"`)
	if err != nil {
		return err
	}
	return nil
}