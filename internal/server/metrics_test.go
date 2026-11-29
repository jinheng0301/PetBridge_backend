package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
	"github.com/jinheng0301/petbridge/internal/platform/metrics"
)

type metricModule struct{}

func (metricModule) Routes(v1 *gin.RouterGroup) {
	v1.GET("/metric-test/:id", func(c *gin.Context) { c.Status(http.StatusOK) })
	v1.GET("/metric-panic", func(*gin.Context) { panic("boom") })
}

// series returns the label sets of a metric that contain want.
func series(t *testing.T, name, want string) (out []string) {
	t.Helper()
	fams, err := metrics.Registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fams {
		if f.GetName() != name {
			continue
		}
		for _, m := range f.GetMetric() {
			var l []string
			for _, p := range m.GetLabel() {
				l = append(l, p.GetName()+"="+p.GetValue())
			}
			if s := strings.Join(l, ","); strings.Contains(s, want) {
				out = append(out, s)
			}
		}
	}
	return out
}

func TestHTTPMetrics_BoundedLabels(t *testing.T) {
	r := NewRouter(logger.New("error", quietLogger()), handler.NewHealthHandler(okProbe, okProbe), metricModule{})
	get := func(method, path string) {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, path, nil))
	}
	for i := 0; i < 1000; i++ {
		get("GET", fmt.Sprintf("/api/v1/metric-test/%d", i))
		get("GET", fmt.Sprintf("/random-%d", i))
		get(fmt.Sprintf("X%d", i), "/random")
	}
	if s := series(t, "petbridge_http_requests_total", "route=/api/v1/metric-test"); len(s) != 1 {
		t.Errorf("route series: %v", s)
	}
	if s := series(t, "petbridge_http_requests_total", "route=unmatched"); len(s) != 2 { // GET and other
		t.Errorf("unmatched series: %v", s)
	}
	get("GET", "/api/v1/metric-panic")
	if s := series(t, "petbridge_http_requests_total", "metric-panic"); len(s) != 1 || !strings.Contains(s[0], "status=500") {
		t.Errorf("panic series: %v", s)
	}
	if s := series(t, "petbridge_panics_total", "where=http"); len(s) != 1 {
		t.Errorf("panics: %v", s)
	}
}

func TestMetrics_NotOnThePublicRouter(t *testing.T) {
	r := NewRouter(logger.New("error", quietLogger()), handler.NewHealthHandler(okProbe, okProbe))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("/metrics on the public router: %d", w.Code)
	}
}
