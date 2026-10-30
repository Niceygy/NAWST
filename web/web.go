package web

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"niceygy.net/nawst/data"
	"niceygy.net/nawst/panicHandler"
)

type ByTimeResult struct {
	Path   string
	Visits int
}

func IsAuthorised(c *echo.Context) bool {
	return c.Request().Header.Get("Authorisation") == os.Getenv("API_PASSWORD")
}

func HandleWeb(c *echo.Context) error {
	if !IsAuthorised(c) {
		return c.String(http.StatusUnauthorized, "Bad Authorisation Password")
	}

	switch c.Request().URL.Path {
	case "/data/lastWeek":
		return HandleLastWeek(c)

	case "/data/forDomain":
		return HandleForDomain(c)

	default:
		return c.NoContent(404)
	}
}

func GetLastMonday(weeksAgo int) time.Time {
	var result time.Time = time.Now()

	const day time.Duration = time.Hour * 24

	result = result.Add((day * -7) * time.Duration(weeksAgo))

	for result.Weekday() != time.Monday {
		result = result.Add(time.Hour * -24)
	}

	return result
}

func HandleForDomain(c *echo.Context) error {
	domain := c.QueryParamOr("domain", "")
	if domain == "" {
		return c.String(404, "Domain not found")
	}

	db, dbCloser := data.OpenDatabase()
	defer dbCloser()

	var requestedWeekStartingDate string = GetLastMonday(0).Format(time.DateOnly)

	rows, err := db.Query("SELECT path, visits FROM pages WHERE weekStarting = ?;", requestedWeekStartingDate)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Visits for %s since %s:\n", domain, requestedWeekStartingDate))

	for rows.Next() {
		if rows.Err() != nil {
			return c.String(http.StatusInternalServerError, rows.Err().Error())
		}

		var path string
		var visits int

		rows.Scan(&path, &visits)

		result.WriteString(fmt.Sprintf("> %s: %d\n", path, visits))
	}

	return c.String(http.StatusOK, result.String())
}

func HandleLastWeek(c *echo.Context) error {
	var lastMon time.Time = GetLastMonday(0)

	domain := c.QueryParamOr("domain", "")
	if domain == "" {
		return c.String(404, "Domain not found")
	}

	var requestedWeekStartingDate string = lastMon.Format(time.DateOnly)
	var todayDate string = time.Now().Format(time.DateOnly)

	db, dbCloser := data.OpenDatabase()
	defer dbCloser()

	rows, err := db.Query("SELECT path, visits FROM pages WHERE domain = ? AND weekStarting = ? ORDER BY visits DESC;", domain, requestedWeekStartingDate)

	panicHandler.PanicIfErr("HandleByTime", err)

	var queryResult []ByTimeResult = []ByTimeResult{}
	var totalVisits int = 0

	for rows.Next() {
		panicHandler.PanicIfErr("HandleByTime", rows.Err())

		var path string
		var visits int
		rows.Scan(&path, &visits)

		totalVisits += visits
		queryResult = append(queryResult, ByTimeResult{
			Path:   path,
			Visits: visits,
		})
	}

	var jResult map[string]any = map[string]any{
		"domain":      domain,
		"from":        requestedWeekStartingDate,
		"to":          todayDate,
		"entries":     len(queryResult),
		"totalVisits": totalVisits,
		"visits":      queryResult,
	}
	jsonData, err := json.Marshal(jResult, json.DefaultOptionsV2())

	return c.String(200, string(jsonData))
}
