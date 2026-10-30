package web

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

type ByTimeResult struct {
	Path   string
	Visits int
}

func IsAuthorised(c *echo.Context) bool {
	return true
	// return c.Request().Header.Get("Authorisation") == os.Getenv("API_PASSWORD")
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
