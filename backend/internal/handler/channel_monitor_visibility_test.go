package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestIsAdminOnlyChannelMonitor(t *testing.T) {
	require.True(t, isAdminOnlyChannelMonitor("Internal Relay [仅管理员]", "OpenAI"))
	require.True(t, isAdminOnlyChannelMonitor("Private Node [ADMIN]", "Custom"))
	require.True(t, isAdminOnlyChannelMonitor("Secret [private]", "Internal"))

	require.False(t, isAdminOnlyChannelMonitor("公益站 · HappyCoding", "公益站号池"))
	require.False(t, isAdminOnlyChannelMonitor("公益站 · AgentRouter", "公益站号池"))
	require.False(t, isAdminOnlyChannelMonitor("Codex (GPT)", "Codex (GPT)"))
	require.False(t, isAdminOnlyChannelMonitor("GPT 满血", "OpenAI"))
}

func TestIsChannelMonitorAdminRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w1 := httptest.NewRecorder()
	c1, _ := gin.CreateTestContext(w1)
	require.False(t, isChannelMonitorAdminRequest(c1))

	c1.Set(string(middleware.ContextKeyUserRole), "user")
	require.False(t, isChannelMonitorAdminRequest(c1))

	c1.Set(string(middleware.ContextKeyUserRole), "admin")
	require.True(t, isChannelMonitorAdminRequest(c1))
}

func TestSortChannelMonitorUserItemsByAvailabilityDesc(t *testing.T) {
	latFast := 450
	latSlow := 1200
	items := []channelMonitorUserListItem{
		{ID: 8, Name: "XingChiAPI", PrimaryStatus: "error", Availability7d: 1.48},
		{ID: 10, Name: "ChatFlowsAI", PrimaryStatus: "degraded", Availability7d: 10.73},
		{ID: 7, Name: "HappyCoding", PrimaryStatus: "operational", Availability7d: 98.84, PrimaryLatencyMs: &latSlow},
		{ID: 13, Name: "芋圆 · Codex (GPT)", PrimaryStatus: "operational", Availability7d: 99.62, PrimaryLatencyMs: &latFast},
		{ID: 9, Name: "AgentRouter", PrimaryStatus: "operational", Availability7d: 99.83, PrimaryLatencyMs: &latSlow},
		{ID: 11, Name: "AnyRouter", PrimaryStatus: "operational", Availability7d: 98.84, PrimaryLatencyMs: &latFast},
	}
	sortChannelMonitorUserItemsByAvailabilityDesc(items)
	got := make([]int64, len(items))
	for i, it := range items {
		got[i] = it.ID
	}
	require.Equal(t, []int64{9, 13, 11, 7, 10, 8}, got)
}
