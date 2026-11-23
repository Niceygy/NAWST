package web

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"niceygy.net/nawst/data"
)

func HandleForDomain(c *echo.Context) error {
	domain := c.QueryParamOr("domain", "")
	if domain == "" {
		return c.String(404, "Domain not found")
	}

	limit := c.QueryParamOr("limit", "10")
	if limit == "" {
		return c.String(404, "Domain not found")
	}

	db, dbCloser := data.OpenDatabase()
	defer dbCloser()

	var requestedWeekStartingDate string = GetLastMonday(0).Format(time.DateOnly)

	rows, err := db.Query("SELECT path, visits FROM pages WHERE weekStarting = ? AND domain = ? ORDER BY visits DESC;", requestedWeekStartingDate, domain)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	var result []string = []string{}
	result = append(result, fmt.Sprintf("Visits for %s since %s:\n", domain, requestedWeekStartingDate))

	for rows.Next() {
		if rows.Err() != nil {
			return c.String(http.StatusInternalServerError, rows.Err().Error())
		}

		var path string
		var visits int

		err = rows.Scan(&path, &visits)
		if err != nil {
			return c.String(http.StatusInternalServerError, err.Error())
		}

		result = append(result, fmt.Sprintf("> %s: %d\n", path, visits))
	}

	var output strings.Builder
	intLimit, err := strconv.Atoi(limit)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	for i := range int(math.Min(float64(intLimit+1), float64(len(result)))) {
		output.WriteString(result[i])
	}

	return c.String(http.StatusOK, output.String())
}
