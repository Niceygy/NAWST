package data

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
	"niceygy.net/nawst/panicHandler"
)

const PAGE_TABLE_STATEMENT string = `
CREATE TABLE IF NOT EXISTS pages (
	key INTEGER PRIMARY KEY,
	domain TEXT,
	path TEXT,
	weekStarting TEXT,
	visits INT,
	viewers INT
)`

const COUNTRY_TABLE_STATEMENT string = `
CREATE TABLE IF NOT EXISTS countries (
	key INTEGER PRIMARY KEY,
	domain TEXT,
	country TEXT,
	weekStarting TEXT,
	views INT
)`

func OpenDatabase() (*sql.DB, func()) {
	// DatabaseLock.Lock()
	db, err := sql.Open("sqlite3", "db/db.sqlite")
	panicHandler.PanicIfErr("OpenDatabase", err)

	dbCloser := func() {
		panicHandler.PanicIfErr("dbCloser", db.Close())
		// DatabaseLock.Unlock()
	}

	return db, dbCloser
}

func MakeTables() {
	db, dbCloser := OpenDatabase()

	defer dbCloser()

	db.Exec(PAGE_TABLE_STATEMENT)
	db.Exec(COUNTRY_TABLE_STATEMENT)
}
