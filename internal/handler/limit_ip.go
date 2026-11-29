package handler

import (
	"net/netip"

	"github.com/gin-gonic/gin"
)

// LimitIP is the client address to count per-IP limits under. One IPv6
// household or server owns a whole /64, so limiting single addresses there
// would limit nothing.
func LimitIP(c *gin.Context) string {
	raw := c.ClientIP()
	a, err := netip.ParseAddr(raw)
	if err != nil {
		return raw
	}
	a = a.Unmap().WithZone("")
	if a.Is4() {
		return a.String()
	}
	return netip.PrefixFrom(a, 64).Masked().String()
}
