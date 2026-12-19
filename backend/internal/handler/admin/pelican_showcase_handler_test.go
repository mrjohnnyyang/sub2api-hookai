package admin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPelicanShowcaseHandlerListGetAndTrigger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "html"), 0o755))

	sampleHTML := "<!DOCTYPE html><html><body><svg><circle cx='10' cy='10' r='5'/></svg></body></html>"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "html", "20261214-163000-gpt-6.3-astra.html"), []byte(sampleHTML), 0o644))

	state := PelicanShowcaseState{
		Models:          []string{"gpt-6.3-astra", "gpt-6.1-sol", "gpt-6-astra"},
		IntervalMinutes: 10,
		NextIndex:       1,
		Running:         false,
		LastRunAt:       "2026-12-14T16:30:00+08:00",
		LastModel:       "gpt-6.3-astra",
	}
	stBytes, _ := json.Marshal(state)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "state.json"), stBytes, 0o644))

	items := []PelicanShowcaseItem{
		{
			ID:           "20261214-163000-gpt-6.3-astra",
			Model:        "gpt-6.3-astra",
			Title:        "鹈鹕骑自行车",
			CreatedAt:    "2026-12-14T16:30:00+08:00",
			DurationMs:   15400,
			FirstTokenMs: 2100,
			Status:       "ok",
			AccountID:    83930,
			AccountPlan:  "team",
			AccountIQ:    "normal",
			HTMLFile:     "20261214-163000-gpt-6.3-astra.html",
			Bytes:        len(sampleHTML),
		},
	}
	itemsBytes, _ := json.Marshal(items)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "items.json"), itemsBytes, 0o644))

	h := NewPelicanShowcaseHandler(dir)
	r := gin.New()
	r.GET("/api/v1/admin/pelican-showcase", h.List)
	r.GET("/api/v1/admin/pelican-showcase/:id/html", h.GetHTML)
	r.POST("/api/v1/admin/pelican-showcase/trigger", h.Trigger)

	// 1. List with inline HTML
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/pelican-showcase?per_model=4", nil)
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var listResp struct {
		Code int                         `json:"code"`
		Data PelicanShowcaseListResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &listResp))
	require.Equal(t, 10, listResp.Data.IntervalMinutes)
	require.Equal(t, "gpt-6.1-sol", listResp.Data.NextModel)
	require.Len(t, listResp.Data.Groups, 3)
	require.Len(t, listResp.Data.Groups[0].Items, 1)
	require.Equal(t, sampleHTML, listResp.Data.Groups[0].Items[0].HTML)

	// 2. GetHTML rejects path traversal (handler-level .. and router-level encoded slash)
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/admin/pelican-showcase/..state/html", nil)
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusBadRequest, w2.Code)
	w2b := httptest.NewRecorder()
	req2b := httptest.NewRequest(http.MethodGet, "/api/v1/admin/pelican-showcase/..%2Fstate.json/html", nil)
	r.ServeHTTP(w2b, req2b)
	require.NotEqual(t, http.StatusOK, w2b.Code)

	// 3. Trigger writes .trigger file
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/pelican-showcase/trigger", bytes.NewBufferString(`{"model":"gpt-6.1-sol"}`))
	req3.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusOK, w3.Code)
	trigRaw, err := os.ReadFile(filepath.Join(dir, ".trigger"))
	require.NoError(t, err)
	require.Contains(t, string(trigRaw), "gpt-6.1-sol")

	// 4. Reject unsupported model
	w4 := httptest.NewRecorder()
	req4 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/pelican-showcase/trigger", bytes.NewBufferString(`{"model":"bad-model"}`))
	req4.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w4, req4)
	require.Equal(t, http.StatusBadRequest, w4.Code)
}

func TestPelicanShowcaseHandlerListForUserRedactsInternalFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "html"), 0o755))
	sampleHTML := "<!DOCTYPE html><html><body><svg></svg></body></html>"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "html", "item1.html"), []byte(sampleHTML), 0o644))

	stBytes, _ := json.Marshal(PelicanShowcaseState{
		Models:          []string{"gpt-6.3-astra"},
		IntervalMinutes: 10,
		LastError:       "secret internal upstream error",
	})
	require.NoError(t, os.WriteFile(filepath.Join(dir, "state.json"), stBytes, 0o644))
	itemsBytes, _ := json.Marshal([]PelicanShowcaseItem{{
		ID:          "item1",
		Model:       "gpt-6.3-astra",
		Title:       "鹈鹕骑自行车",
		GroupID:     9,
		GroupName:   "自用",
		AccountID:   83944,
		AccountName: "secret@example.com",
		AccountPlan: "team",
		AccountIQ:   "normal",
		HTMLFile:    "item1.html",
		DurationMs:  12000,
	}})
	require.NoError(t, os.WriteFile(filepath.Join(dir, "items.json"), itemsBytes, 0o644))

	h := NewPelicanShowcaseHandler(dir)
	r := gin.New()
	r.GET("/api/v1/pelican-showcase", h.ListForUser)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/pelican-showcase", nil))
	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data PelicanShowcaseListResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Empty(t, resp.Data.LastError)
	require.Len(t, resp.Data.Groups, 1)
	require.Len(t, resp.Data.Groups[0].Items, 1)
	it := resp.Data.Groups[0].Items[0]
	require.Zero(t, it.AccountID)
	require.Empty(t, it.AccountName)
	require.Empty(t, it.AccountPlan)
	require.Empty(t, it.AccountIQ)
	require.Zero(t, it.GroupID)
	require.Empty(t, it.GroupName)
	require.Equal(t, sampleHTML, it.HTML)
}

func TestPelicanShowcaseHandlerUpdateSettings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	stBytes, _ := json.Marshal(PelicanShowcaseState{
		Models:          []string{"gpt-6.3-astra", "gpt-6-astra"},
		IntervalMinutes: 10,
	})
	require.NoError(t, os.WriteFile(filepath.Join(dir, "state.json"), stBytes, 0o644))

	h := NewPelicanShowcaseHandler(dir)
	r := gin.New()
	r.GET("/api/v1/admin/pelican-showcase", h.List)
	r.GET("/api/v1/pelican-showcase", h.ListForUser)
	r.PUT("/api/v1/admin/pelican-showcase/settings", h.UpdateSettings)

	// Valid updates: 60 (1h), 30 (30m), 0 (paused)
	for _, iv := range []int{60, 30, 0} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/pelican-showcase/settings",
			bytes.NewBufferString(fmt.Sprintf(`{"interval_minutes":%d}`, iv)))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code)

		for _, ep := range []string{"/api/v1/admin/pelican-showcase", "/api/v1/pelican-showcase"} {
			wg := httptest.NewRecorder()
			r.ServeHTTP(wg, httptest.NewRequest(http.MethodGet, ep, nil))
			require.Equal(t, http.StatusOK, wg.Code)
			var resp struct {
				Data PelicanShowcaseListResponse `json:"data"`
			}
			require.NoError(t, json.Unmarshal(wg.Body.Bytes(), &resp))
			require.Equal(t, iv, resp.Data.IntervalMinutes)
		}
	}

	// Reject invalid intervals & missing field
	for _, body := range []string{`{}`, `{"interval_minutes":-1}`, `{"interval_minutes":15}`, `{"interval_minutes":999}`} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/pelican-showcase/settings", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code)
	}
}

func TestPelicanShowcaseHandlerRenderHTMLSignatureAndHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "html"), 0o755))
	sampleHTML := "<!DOCTYPE html><html><body><svg viewBox=\"0 0 100 100\"></svg><script>requestAnimationFrame(()=>{});</script></body></html>"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "html", "item1.html"), []byte(sampleHTML), 0o644))
	itemsBytes, _ := json.Marshal([]PelicanShowcaseItem{{
		ID:       "item1",
		Model:    "gpt-6.3-astra",
		Title:    "鹈鹕骑自行车",
		HTMLFile: "item1.html",
	}})
	require.NoError(t, os.WriteFile(filepath.Join(dir, "items.json"), itemsBytes, 0o644))

	h := NewPelicanShowcaseHandler(dir)
	r := gin.New()
	r.GET("/api/v1/pelican-showcase", h.ListForUser)
	r.GET("/api/v1/hookai-pelican-showcase-render/:id", h.RenderHTML)

	// 1. ListForUser emits signed render_url
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/pelican-showcase?include_html=0", nil))
	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Data PelicanShowcaseListResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Data.Groups, 2)
	require.Len(t, resp.Data.Groups[0].Items, 1)
	renderURL := resp.Data.Groups[0].Items[0].RenderURL
	require.Contains(t, renderURL, "/api/v1/hookai-pelican-showcase-render/item1?exp=")
	require.Empty(t, resp.Data.Groups[0].Items[0].HTML)

	// 2. Valid signed URL serves HTML with isolated CSP & SAMEORIGIN
	wr := httptest.NewRecorder()
	r.ServeHTTP(wr, httptest.NewRequest(http.MethodGet, renderURL, nil))
	require.Equal(t, http.StatusOK, wr.Code)
	require.Contains(t, wr.Header().Get("Content-Type"), "text/html")
	require.Equal(t, "SAMEORIGIN", wr.Header().Get("X-Frame-Options"))
	csp := wr.Header().Get("Content-Security-Policy")
	require.Contains(t, csp, "default-src 'none'")
	require.Contains(t, csp, "script-src 'unsafe-inline'")
	require.Contains(t, csp, "connect-src 'none'")
	require.Contains(t, csp, "frame-ancestors 'self'")
	require.Equal(t, sampleHTML, wr.Body.String())
	require.NotContains(t, wr.Body.String(), "data-hookai-thumb")

	// 2b. Preview mode (?preview=1) injects freeze shim while preserving valid HTML & isolated CSP
	wp := httptest.NewRecorder()
	r.ServeHTTP(wp, httptest.NewRequest(http.MethodGet, renderURL+"&preview=1", nil))
	require.Equal(t, http.StatusOK, wp.Code)
	require.Contains(t, wp.Body.String(), "data-hookai-thumb")
	require.Contains(t, wp.Body.String(), "animation-play-state:paused")

	// 3. Reject missing, tampered, or expired signatures
	for _, bad := range []string{
		"/api/v1/hookai-pelican-showcase-render/item1",
		renderURL + "deadbeef",
		"/api/v1/hookai-pelican-showcase-render/item1?exp=1000&sig=" + signPelicanRenderToken("item1", 1000),
	} {
		wb := httptest.NewRecorder()
		r.ServeHTTP(wb, httptest.NewRequest(http.MethodGet, bad, nil))
		require.Equal(t, http.StatusUnauthorized, wb.Code)
	}
}
