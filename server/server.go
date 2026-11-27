package server

import (
	"embed"
	"log"
	"net/http"
	"os"
	"runtime/debug"

	"github.com/labstack/echo/v5"
	"niceygy.net/nawst/data"
)

//go:embed widget.js
var JSWidgetContent embed.FS
var JSWidgetText string = ""

func HandleServer(c *echo.Context) error {
	log.Printf("Got request for %s", c.Request().URL.Path)
	switch c.Request().URL.Path {
	case "/script/ingest":
		data.CreateNewEntry(c.Request().Body)
		return c.NoContent(http.StatusOK)

	case "/script/errorIngest":
		data.CreateNewErrorEntry(c.Request().Body)
		return c.NoContent(http.StatusOK)

	case "/script/js":
		if len(JSWidgetText) < 1 {
			info, _ := debug.ReadBuildInfo()
			var renderData map[string]any = map[string]any{
				"serverAddress": os.Getenv("PUBLIC_ENDPOINT"),
				"buildVersion":  info.Main.Version,
			}

			JSWidgetText = RenderTemplate(JSWidgetContent, "widget.js", renderData)
		}
		c.Response().WriteHeader(http.StatusOK)
		c.Response().Header().Add("Content-Type", "application/javascript")
		_, err := c.Response().Write([]byte(JSWidgetText))
		return err

	default:
		return c.NoContent(http.StatusNotFound)
	}
}
