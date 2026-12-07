package util

import (
	"net/http"
	"strings"
)

func IsFilteredHttpRoute(r *http.Request) bool {
	switch {
	case strings.Contains(r.RequestURI, "health"):
		return true
	case strings.Contains(r.RequestURI, "debug"):
		return true
	case strings.Contains(r.RequestURI, "metric"):
		return true
	}

	return false
}
