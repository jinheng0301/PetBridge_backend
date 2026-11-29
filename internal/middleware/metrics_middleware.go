package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/platform/metrics"
)

// Metrics counts and times requests by route template. Unknown paths and
// methods share one label value each, or a scanner could create endless series.
// longLived is a route whose requests last as long as their connection: it is
// counted but neither timed nor part of the in-flight gauge.
func Metrics(longLived string) gin.HandlerFunc {
	return func(c *gin.Context) {
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		method := knownMethod(c.Request.Method)
		timed := route != longLived
		start := time.Now()
		if timed {
			metrics.HTTPInFlight.Inc()
			defer metrics.HTTPInFlight.Dec()
		}
		c.Next()
		metrics.HTTPRequests.WithLabelValues(method, route, strconv.Itoa(c.Writer.Status())).Inc()
		if timed {
			metrics.HTTPDuration.WithLabelValues(method, route).Observe(time.Since(start).Seconds())
		}
	}
}

func knownMethod(m string) string {
	switch m {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions:
		return m
	}
	return "other"
}
