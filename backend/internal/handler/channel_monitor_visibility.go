package handler

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

// isAdminOnlyChannelMonitor returns true for explicitly marked internal/admin-only
// monitors that must not be exposed to regular non-admin users (filtered from list + 404 on detail).
func isAdminOnlyChannelMonitor(name, groupName string) bool {
	combined := strings.ToLower(strings.TrimSpace(name) + " " + strings.TrimSpace(groupName))
	if combined == "" {
		return false
	}
	adminOnlyMarkers := []string{
		"仅管理员",
		"[admin]",
		"admin_only",
		"admin-only",
		"[private]",
	}
	for _, marker := range adminOnlyMarkers {
		if strings.Contains(combined, marker) {
			return true
		}
	}
	return false
}

func isChannelMonitorAdminRequest(c *gin.Context) bool {
	if c == nil {
		return false
	}
	role, ok := middleware.GetUserRoleFromContext(c)
	return ok && strings.EqualFold(strings.TrimSpace(role), "admin")
}
