package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/model"
)

// AppVersionHeader carries the app's version (MAJOR.MINOR.PATCH) on every
// REST request.
const AppVersionHeader = "X-App-Version"

// ParseAppVersion reads "1.2.3"; a "+build" or "-pre" suffix is ignored and
// missing parts count as 0, as in the app's compareAppVersions. More than
// three parts or a part that is not a number is not a version.
func ParseAppVersion(s string) ([3]int, bool) {
	var v [3]int
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "+-"); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return v, false
	}
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// CompareAppVersions is negative when a < b, 0 when equal, positive when a > b.
func CompareAppVersions(a, b [3]int) int {
	for i := range a {
		if a[i] != b[i] {
			return a[i] - b[i]
		}
	}
	return 0
}

// MinAppVersion answers 426 UPGRADE_REQUIRED to an app older than min. A
// request without a readable X-App-Version (curl, tools, old tests) passes,
// and so does everything when min itself cannot be read.
func MinAppVersion(min string) gin.HandlerFunc {
	floor, ok := ParseAppVersion(min)
	return func(c *gin.Context) {
		if !ok {
			c.Next()
			return
		}
		v, sent := ParseAppVersion(c.GetHeader(AppVersionHeader))
		if sent && CompareAppVersions(v, floor) < 0 {
			handler.Fail(c, http.StatusUpgradeRequired, model.CodeUpgradeRequired, "app version too old")
			return
		}
		c.Next()
	}
}
