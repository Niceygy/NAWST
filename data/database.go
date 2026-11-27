package data

import (
	"database/sql"
	"log"
	"os"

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

const ERRORS_TABLE_STATEMENT string = `
CREATE TABLE IF NOT EXISTS errors (
	key INTEGER PRIMARY KEY,
	url TEXT,
	errorMessage TEXT
)`

var dbFilePath string = "/app/db/db.sqlite"

func OpenDatabase() (*sql.DB, func()) {
	if len(dbFilePath) < 1 {
		dir := os.Getenv("DATA_PATH")
		if len(dir) < 1 {
			log.Panicf("DATA_PATH is nil! (Got '%s')", dir)
		} else {
			dbFilePath = dir + "/db.sqlite"
			log.Printf("Using database file at '%s'", dbFilePath)
		}
	} else {
		log.Printf("Using database file %s", dbFilePath)
	}

	db, err := sql.Open("sqlite3", dbFilePath)
	panicHandler.PanicIfErr("OpenDatabase", err)

	dbCloser := func() {
		panicHandler.PanicIfErr("dbCloser", db.Close())
	}

	log.Println("OpenDatabase returned")

	return db, dbCloser
}

func MakeTables() {
	db, dbCloser := OpenDatabase()

	defer dbCloser()

	_, err := db.Exec(PAGE_TABLE_STATEMENT)
	panicHandler.PanicIfErr("MakeTables", err)
	_, err = db.Exec(COUNTRY_TABLE_STATEMENT)
	panicHandler.PanicIfErr("MakeTables", err)
	_, err = db.Exec(ERRORS_TABLE_STATEMENT)
	panicHandler.PanicIfErr("MakeTables", err)
}
