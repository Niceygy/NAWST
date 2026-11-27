package data

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"time"

	"niceygy.net/nawst/panicHandler"
)

func UpdatePageTable(domain string, path string, week time.Time) {
	db, dbCloser := OpenDatabase()

	defer dbCloser()
	res := db.QueryRow("SELECT COUNT(*) FROM pages WHERE domain = ? AND path = ?;", domain, path)
	var rows int
	res.Scan(&rows)

	var hasRow bool = rows > 0
	fmt.Print(hasRow)

	if hasRow {
		_, err := db.Exec("UPDATE pages SET visits = visits + 1 WHERE domain = ? AND path = ? AND weekStarting = ?", domain, path, week.Format(time.DateOnly))
		// fmt.Printf("UPDATE pages SET visits = visits + 1 WHERE domain = %s AND path = %s AND weekStarting = %s", domain, path, week.Format(time.DateOnly))
		panicHandler.PanicIfErr("UpdatePageTable", err)
	} else {
		r, err := db.Exec("INSERT INTO pages (domain, path, weekStarting, visits, viewers) VALUES (?, ?, ?, ?, ?);",
			domain, path, week.Format(time.DateOnly), 1, 1)
		// fmt.Printf("INSERT INTO pages (domain, path, weekStarting, visits, viewers) VALUES (%s, %s, %s, %d, %d);",
		// domain, path, week.Format(time.DateOnly), 1, 1)
		fmt.Print(r)
		panicHandler.PanicIfErr("UpdatePageTable", err)
	}

}

func UpdateCountryTable(domain string, country string, week time.Time) {
	db, dbCloser := OpenDatabase()

	defer dbCloser()
	var res *sql.Row = db.QueryRow("SELECT COUNT(*) FROM countries WHERE domain = ? AND country = ?;", domain, country)
	// log.Printf("SELECT COUNT(*) FROM countries WHERE domain = %s AND country = %s;", domain, country)
	var rows int
	res.Scan(&rows)

	var hasRow bool = rows > 0
	// log.Print(hasRow)

	if hasRow {
		_, err := db.Exec("UPDATE countries SET views = views + 1 WHERE domain = ? AND country = ? AND weekStarting = ?;", domain, country, week.Format(time.DateOnly))
		panicHandler.PanicIfErr("UpdatePageTable", err)
	} else {
		_, err := db.Exec("INSERT INTO countries (domain, country, weekStarting, views) VALUES (?, ?, ?, ?);",
			domain, country, week.Format(time.DateOnly), 1)
		// fmt.Print(r.RowsAffected())
		panicHandler.PanicIfErr("UpdatePageTable", err)
	}
}

func CreateNewEntry(body io.ReadCloser) {
	log.Println("CreateNewEntry")
	new := WebViewEntry{}
	new.FromJSONBody(body)

	var monday time.Time = time.Now()

	for monday.Weekday() != time.Monday {
		monday = monday.Add((time.Hour * -24))
	}

	// log.Printf("Found monday %s", monday.Format(time.DateOnly))

	// UpdateCountryTable(new.Domain, new.Country, monday)
	UpdatePageTable(new.Domain, new.Path, monday)
}

func CreateNewErrorEntry(body io.ReadCloser) {
	new := WebErrorEntry{}
	new.FromJSONBody(body)

	db, dbCloser := OpenDatabase()

	defer dbCloser()

	var fullUrl string = new.Domain + new.Path

	_, err := db.Exec("INSERT INTO errors (url, errorMessage) VALUES (?, ?);", fullUrl, new.Message)
	panicHandler.PanicIfErr("UpdateErrorsTable", err)
}
