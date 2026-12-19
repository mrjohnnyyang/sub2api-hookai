package admin

import (
	"strconv"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GetIQSummary handles returning live mark-only IQ status counts under current filters.
// GET /api/v1/admin/accounts/iq-summary
func (h *AccountHandler) GetIQSummary(c *gin.Context) {
	platform := c.Query("platform")
	accountType := c.Query("type")
	status := c.Query("status")
	search := strings.TrimSpace(c.Query("search"))
	if len(search) > 100 {
		search = search[:100]
	}
	privacyMode := strings.TrimSpace(c.Query("privacy_mode"))
	usageWindow := strings.TrimSpace(c.Query("usage_window"))
	planType := strings.TrimSpace(c.Query("plan_type"))
	if len(planType) > 100 {
		planType = planType[:100]
	}

	var groupID int64
	if groupIDStr := c.Query("group"); groupIDStr != "" {
		if groupIDStr == accountListGroupUngroupedQueryValue {
			groupID = service.AccountListGroupUngrouped
		} else {
			parsedGroupID, parseErr := strconv.ParseInt(groupIDStr, 10, 64)
			if parseErr != nil || parsedGroupID < 0 {
				response.ErrorFrom(c, infraerrors.BadRequest("INVALID_GROUP_FILTER", "invalid group filter"))
				return
			}
			groupID = parsedGroupID
		}
	}

	provider, ok := h.adminService.(service.AccountIQSummaryProvider)
	if !ok {
		response.Success(c, &service.AccountIQSummary{})
		return
	}
	summary, err := provider.GetAccountIQSummary(c.Request.Context(), platform, accountType, status, search, groupID, privacyMode, usageWindow, planType)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, summary)
}
