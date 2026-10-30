package data

import (
	"encoding/json"
	"io"

	"niceygy.net/nawst/panicHandler"
)

type WebViewEntry struct {
	Domain  string
	Path    string
	Country string
}

func (w *WebViewEntry) FromJSONBody(body io.ReadCloser) {
	jsonMap := make(map[string]any)
	err := json.NewDecoder(body).Decode(&jsonMap)
	panicHandler.PanicIfErr("WebViewEntry.FromJSONBody", err)

	if val, ok := jsonMap["tz"].(string); ok {
		w.Country = GetCountryFromTZ(val)
	} else {
		w.Country = "Unknown"
	}

	if val, ok := jsonMap["dm"].(string); ok {
		w.Domain = val
	}

	if val, ok := jsonMap["pt"].(string); ok {
		w.Path = val
	}
}

type WebErrorEntry struct {
	Domain  string
	Path    string
	Message string
}

func (w *WebErrorEntry) FromJSONBody(body io.ReadCloser) {
	jsonMap := make(map[string]any)
	err := json.NewDecoder(body).Decode(&jsonMap)
	panicHandler.PanicIfErr("WebErrorEntry.FromJSONBody", err)

	if val, ok := jsonMap["ms"].(string); ok {
		w.Message = GetCountryFromTZ(val)
	} else {
		w.Message = "Unknown"
	}

	if val, ok := jsonMap["dm"].(string); ok {
		w.Domain = val
	}

	if val, ok := jsonMap["pt"].(string); ok {
		w.Path = val
	}
}
