package admin

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

const (
	defaultPelicanShowcaseDir       = "/app/data/pelican-showcase"
	defaultPelicanShowcaseInterval  = 30
	defaultPelicanShowcasePerModel  = 5
	maxPelicanShowcasePerModel      = 12
	maxPelicanShowcaseHTMLReadBytes = 256 * 1024
)

var (
	defaultPelicanShowcaseModels    = []string{"gpt-6.3-astra", "gpt-6-astra"}
	pelicanSafeIDPattern            = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,128}$`)
	allowedPelicanShowcaseIntervals = map[int]bool{
		0:   true,
		10:  true,
		30:  true,
		60:  true,
		120: true,
		360: true,
	}
	pelicanRenderSecretOnce sync.Once
	pelicanRenderSecretKey  []byte
)

const (
	pelicanRenderBucketSeconds = 7200 // 2h buckets -> deterministic render_url for 2h, valid 2-4h
	pelicanRenderCSP           = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src data:; connect-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"
	// Thumbnail preview shim: lets initial JS build SVG elements/spokes/viewBox & run 2 animation frames
	// so the card displays an exact crisp snapshot, then freezes rAF/CSS/SMIL to keep /monitor at 0% idle CPU.
	pelicanPreviewFreezeShim = `<style data-hookai-thumb>*,*::before,*::after{animation-play-state:paused!important;transition:none!important}</style><script data-hookai-thumb>(function(){var r=window.requestAnimationFrame.bind(window),st=window.setTimeout.bind(window),n=0;window.requestAnimationFrame=function(cb){if(n>=2)return 0;n++;return r(cb);};window.setInterval=function(){return 0;};window.setTimeout=function(fn,ms){if((ms|0)<=50&&n<2)return st(fn,ms);return 0;};document.addEventListener('DOMContentLoaded',function(){var s=document.querySelectorAll('svg');for(var i=0;i<s.length;i++)if(s[i].pauseAnimations)try{s[i].pauseAnimations();if(s[i].setCurrentTime)s[i].setCurrentTime(0.5);}catch(e){}});})();</script>`
)

var (
	pelicanHeadOpenPattern = regexp.MustCompile(`(?i)<head(?:\s[^>]*)?>`)
	pelicanHTMLOpenPattern = regexp.MustCompile(`(?i)<html(?:\s[^>]*)?>`)
)

func injectPelicanPreviewFreezeShim(htmlStr string) string {
	if loc := pelicanHeadOpenPattern.FindStringIndex(htmlStr); loc != nil {
		return htmlStr[:loc[1]] + pelicanPreviewFreezeShim + htmlStr[loc[1]:]
	}
	if loc := pelicanHTMLOpenPattern.FindStringIndex(htmlStr); loc != nil {
		return htmlStr[:loc[1]] + pelicanPreviewFreezeShim + htmlStr[loc[1]:]
	}
	return pelicanPreviewFreezeShim + htmlStr
}

func getPelicanRenderSecret() []byte {
	pelicanRenderSecretOnce.Do(func() {
		if seed := strings.TrimSpace(os.Getenv("JWT_SECRET")); seed != "" {
			sum := sha256.Sum256([]byte("hookai:pelican-render:" + seed))
			pelicanRenderSecretKey = sum[:]
			return
		}
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		pelicanRenderSecretKey = buf
	})
	return pelicanRenderSecretKey
}

func signPelicanRenderToken(stem string, exp int64) string {
	mac := hmac.New(sha256.New, getPelicanRenderSecret())
	_, _ = fmt.Fprintf(mac, "%s:%d", stem, exp)
	return hex.EncodeToString(mac.Sum(nil))
}

func buildPelicanRenderURL(stem string, now time.Time) string {
	exp := ((now.Unix() / pelicanRenderBucketSeconds) + 2) * pelicanRenderBucketSeconds
	sig := signPelicanRenderToken(stem, exp)
	return fmt.Sprintf("/api/v1/hookai-pelican-showcase-render/%s?exp=%d&sig=%s", stem, exp, sig)
}

// PelicanShowcaseConfig mirrors config.json shared between admin API and host probe script.
type PelicanShowcaseConfig struct {
	IntervalMinutes *int   `json:"interval_minutes"`
	UpdatedAt       string `json:"updated_at,omitempty"`
}

// PelicanShowcaseState mirrors state.json written by /usr/local/sbin/sub2api-pelican-probe.py.
type PelicanShowcaseState struct {
	Models          []string `json:"models"`
	IntervalMinutes int      `json:"interval_minutes"`
	NextIndex       int      `json:"next_index"`
	Running         bool     `json:"running"`
	RunningModel    string   `json:"running_model"`
	LastRunAt       string   `json:"last_run_at"`
	LastModel       string   `json:"last_model"`
	LastError       string   `json:"last_error"`
}

// PelicanShowcaseItem mirrors each artwork metadata entry in items.json.
type PelicanShowcaseItem struct {
	ID           string `json:"id"`
	Model        string `json:"model"`
	Title        string `json:"title"`
	CreatedAt    string `json:"created_at"`
	DurationMs   int    `json:"duration_ms"`
	FirstTokenMs int    `json:"first_token_ms"`
	Status       string `json:"status"`
	GroupID      int64  `json:"group_id"`
	GroupName    string `json:"group_name"`
	AccountID    int64  `json:"account_id"`
	AccountName  string `json:"account_name"`
	AccountPlan  string `json:"account_plan"`
	AccountIQ    string `json:"account_iq"`
	HTMLFile     string `json:"html_file"`
	Bytes        int    `json:"bytes"`
	RenderURL    string `json:"render_url,omitempty"`
	HTML         string `json:"html,omitempty"`
}

// PelicanShowcaseGroup groups recent artworks under one model name.
type PelicanShowcaseGroup struct {
	Model string                `json:"model"`
	Items []PelicanShowcaseItem `json:"items"`
}

// PelicanShowcaseListResponse is returned by GET /api/v1/admin/pelican-showcase.
type PelicanShowcaseListResponse struct {
	IntervalMinutes int                    `json:"interval_minutes"`
	Models          []string               `json:"models"`
	NextModel       string                 `json:"next_model"`
	Running         bool                   `json:"running"`
	RunningModel    string                 `json:"running_model"`
	LastRunAt       string                 `json:"last_run_at"`
	LastModel       string                 `json:"last_model"`
	LastError       string                 `json:"last_error"`
	TotalCount      int                    `json:"total_count"`
	Groups          []PelicanShowcaseGroup `json:"groups"`
}

// PelicanShowcaseHandler serves admin-only live Pelican visual intelligence artworks.
type PelicanShowcaseHandler struct {
	baseDir string
}

// NewPelicanShowcaseHandler creates a PelicanShowcaseHandler.
// If baseDir is empty, it resolves PELICAN_SHOWCASE_DIR -> DATA_DIR/pelican-showcase -> /app/data/pelican-showcase.
func NewPelicanShowcaseHandler(baseDir string) *PelicanShowcaseHandler {
	dir := strings.TrimSpace(baseDir)
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv("PELICAN_SHOWCASE_DIR"))
	}
	if dir == "" {
		if dataDir := strings.TrimSpace(os.Getenv("DATA_DIR")); dataDir != "" {
			dir = filepath.Join(dataDir, "pelican-showcase")
		} else {
			dir = defaultPelicanShowcaseDir
		}
	}
	return &PelicanShowcaseHandler{baseDir: dir}
}

func (h *PelicanShowcaseHandler) readConfigInterval() (int, bool) {
	raw, err := os.ReadFile(filepath.Join(h.baseDir, "config.json"))
	if err != nil {
		return 0, false
	}
	var cfg PelicanShowcaseConfig
	if err := json.Unmarshal(raw, &cfg); err != nil || cfg.IntervalMinutes == nil {
		return 0, false
	}
	if !allowedPelicanShowcaseIntervals[*cfg.IntervalMinutes] {
		return 0, false
	}
	return *cfg.IntervalMinutes, true
}

func (h *PelicanShowcaseHandler) readState() PelicanShowcaseState {
	st := PelicanShowcaseState{
		Models:          append([]string(nil), defaultPelicanShowcaseModels...),
		IntervalMinutes: defaultPelicanShowcaseInterval,
	}
	if raw, err := os.ReadFile(filepath.Join(h.baseDir, "state.json")); err == nil {
		var parsed PelicanShowcaseState
		if err := json.Unmarshal(raw, &parsed); err == nil {
			if len(parsed.Models) > 0 {
				st.Models = parsed.Models
			}
			if parsed.IntervalMinutes > 0 {
				st.IntervalMinutes = parsed.IntervalMinutes
			}
			if len(st.Models) > 0 {
				st.NextIndex = ((parsed.NextIndex % len(st.Models)) + len(st.Models)) % len(st.Models)
			}
			st.Running = parsed.Running
			st.RunningModel = parsed.RunningModel
			st.LastRunAt = parsed.LastRunAt
			st.LastModel = parsed.LastModel
			st.LastError = parsed.LastError
		}
	}
	if cfgInterval, ok := h.readConfigInterval(); ok {
		st.IntervalMinutes = cfgInterval
	}
	return st
}

func (h *PelicanShowcaseHandler) readItems() []PelicanShowcaseItem {
	raw, err := os.ReadFile(filepath.Join(h.baseDir, "items.json"))
	if err != nil {
		return nil
	}
	var items []PelicanShowcaseItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	return items
}

func (h *PelicanShowcaseHandler) readSafeHTML(filename string) (string, error) {
	name := strings.TrimSpace(filename)
	if !strings.HasSuffix(name, ".html") {
		name += ".html"
	}
	stem := strings.TrimSuffix(name, ".html")
	if !pelicanSafeIDPattern.MatchString(stem) || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return "", infraerrors.BadRequest("INVALID_SHOWCASE_ID", "invalid showcase id")
	}
	fullPath := filepath.Join(h.baseDir, "html", name)
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", infraerrors.NotFound("SHOWCASE_NOT_FOUND", "showcase artwork not found")
		}
		return "", err
	}
	if info.Size() > maxPelicanShowcaseHTMLReadBytes {
		return "", infraerrors.BadRequest("SHOWCASE_TOO_LARGE", "showcase artwork too large")
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// List handles GET /api/v1/admin/pelican-showcase (full admin metadata).
func (h *PelicanShowcaseHandler) List(c *gin.Context) {
	h.listInternal(c, false)
}

// ListForUser handles GET /api/v1/pelican-showcase for regular authenticated users,
// stripping internal account IDs, emails, plans, IQ marks, group names, and error details.
func (h *PelicanShowcaseHandler) ListForUser(c *gin.Context) {
	h.listInternal(c, true)
}

func (h *PelicanShowcaseHandler) listInternal(c *gin.Context, redact bool) {
	perModel := defaultPelicanShowcasePerModel
	if raw := strings.TrimSpace(c.Query("per_model")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 1 {
			if v > maxPelicanShowcasePerModel {
				v = maxPelicanShowcasePerModel
			}
			perModel = v
		}
	}
	includeHTML := true
	if raw := strings.TrimSpace(c.Query("include_html")); raw == "0" || strings.EqualFold(raw, "false") {
		includeHTML = false
	}

	st := h.readState()
	allItems := h.readItems()

	byModel := make(map[string][]PelicanShowcaseItem, len(st.Models))
	extraModels := make([]string, 0)
	knownModels := make(map[string]struct{}, len(st.Models))
	for _, m := range st.Models {
		knownModels[m] = struct{}{}
	}
	for _, item := range allItems {
		if item.Model == "" {
			continue
		}
		if _, ok := knownModels[item.Model]; !ok {
			knownModels[item.Model] = struct{}{}
			extraModels = append(extraModels, item.Model)
		}
		if len(byModel[item.Model]) >= perModel {
			continue
		}
		if item.HTMLFile != "" {
			stem := strings.TrimSuffix(strings.TrimSpace(item.HTMLFile), ".html")
			if pelicanSafeIDPattern.MatchString(stem) {
				item.RenderURL = buildPelicanRenderURL(stem, time.Now())
			}
			if includeHTML {
				if htmlStr, err := h.readSafeHTML(item.HTMLFile); err == nil {
					item.HTML = htmlStr
				}
			}
		}
		if redact {
			item.GroupID = 0
			item.GroupName = ""
			item.AccountID = 0
			item.AccountName = ""
			item.AccountPlan = ""
			item.AccountIQ = ""
		}
		byModel[item.Model] = append(byModel[item.Model], item)
	}

	modelOrder := append(append([]string(nil), st.Models...), extraModels...)
	groups := make([]PelicanShowcaseGroup, 0, len(modelOrder))
	totalCount := 0
	for _, m := range modelOrder {
		items := byModel[m]
		if items == nil {
			items = []PelicanShowcaseItem{}
		}
		totalCount += len(items)
		groups = append(groups, PelicanShowcaseGroup{
			Model: m,
			Items: items,
		})
	}

	nextModel := ""
	if len(st.Models) > 0 {
		nextModel = st.Models[st.NextIndex%len(st.Models)]
	}

	lastError := st.LastError
	if redact {
		lastError = ""
	}
	response.Success(c, PelicanShowcaseListResponse{
		IntervalMinutes: st.IntervalMinutes,
		Models:          st.Models,
		NextModel:       nextModel,
		Running:         st.Running,
		RunningModel:    st.RunningModel,
		LastRunAt:       st.LastRunAt,
		LastModel:       st.LastModel,
		LastError:       lastError,
		TotalCount:      totalCount,
		Groups:          groups,
	})
}

// GetHTML handles GET /api/v1/admin/pelican-showcase/:id/html
func (h *PelicanShowcaseHandler) GetHTML(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	htmlStr, err := h.readSafeHTML(id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"id":   id,
		"html": htmlStr,
	})
}

type pelicanTriggerRequest struct {
	Model string `json:"model"`
}

// Trigger handles POST /api/v1/admin/pelican-showcase/trigger
func (h *PelicanShowcaseHandler) Trigger(c *gin.Context) {
	var req pelicanTriggerRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorFrom(c, infraerrors.BadRequest("INVALID_REQUEST", "invalid JSON payload"))
			return
		}
	}

	st := h.readState()
	if st.Running {
		response.Success(c, gin.H{
			"accepted":        false,
			"already_running": true,
			"running_model":   st.RunningModel,
		})
		return
	}

	model := strings.TrimSpace(req.Model)
	if model != "" && model != "all" {
		allowed := false
		for _, m := range st.Models {
			if m == model {
				allowed = true
				break
			}
		}
		if !allowed {
			response.ErrorFrom(c, infraerrors.BadRequest("UNSUPPORTED_MODEL", "unsupported showcase model"))
			return
		}
	}

	if err := os.MkdirAll(h.baseDir, 0o775); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "TRIGGER_FAILED", "message": "failed to prepare showcase directory"})
		return
	}

	payload, _ := json.Marshal(map[string]string{
		"model":        model,
		"requested_at": time.Now().Format(time.RFC3339),
	})
	tmpPath := filepath.Join(h.baseDir, ".trigger.tmp")
	trigPath := filepath.Join(h.baseDir, ".trigger")
	if err := os.WriteFile(tmpPath, payload, 0o644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "TRIGGER_FAILED", "message": "failed to write trigger file"})
		return
	}
	if err := os.Rename(tmpPath, trigPath); err != nil {
		_ = os.Remove(tmpPath)
		c.JSON(http.StatusInternalServerError, gin.H{"code": "TRIGGER_FAILED", "message": "failed to activate trigger file"})
		return
	}

	target := model
	if target == "" && len(st.Models) > 0 {
		target = st.Models[st.NextIndex%len(st.Models)]
	}
	response.Success(c, gin.H{
		"accepted":        true,
		"already_running": false,
		"model":           target,
	})
}

type pelicanSettingsRequest struct {
	IntervalMinutes *int `json:"interval_minutes"`
}

// UpdateSettings handles PUT /api/v1/admin/pelican-showcase/settings to adjust auto-generation interval.
func (h *PelicanShowcaseHandler) UpdateSettings(c *gin.Context) {
	var req pelicanSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.IntervalMinutes == nil {
		response.ErrorFrom(c, infraerrors.BadRequest("INVALID_REQUEST", "interval_minutes is required"))
		return
	}
	interval := *req.IntervalMinutes
	if !allowedPelicanShowcaseIntervals[interval] {
		response.ErrorFrom(c, infraerrors.BadRequest("INVALID_INTERVAL", "unsupported interval_minutes (allowed: 0, 10, 30, 60, 120, 360)"))
		return
	}
	if err := os.MkdirAll(h.baseDir, 0o775); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "SETTINGS_WRITE_FAILED", "message": "failed to prepare showcase directory"})
		return
	}
	updatedAt := time.Now().Format(time.RFC3339)
	payload, err := json.MarshalIndent(PelicanShowcaseConfig{
		IntervalMinutes: &interval,
		UpdatedAt:       updatedAt,
	}, "", "  ")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "SETTINGS_WRITE_FAILED", "message": "failed to serialize showcase settings"})
		return
	}
	payload = append(payload, '\n')
	tmpPath := filepath.Join(h.baseDir, ".config.json.tmp")
	cfgPath := filepath.Join(h.baseDir, "config.json")
	if err := os.WriteFile(tmpPath, payload, 0o644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "SETTINGS_WRITE_FAILED", "message": "failed to write showcase settings"})
		return
	}
	if err := os.Rename(tmpPath, cfgPath); err != nil {
		_ = os.Remove(tmpPath)
		c.JSON(http.StatusInternalServerError, gin.H{"code": "SETTINGS_WRITE_FAILED", "message": "failed to activate showcase settings"})
		return
	}
	response.Success(c, gin.H{
		"interval_minutes": interval,
		"updated_at":       updatedAt,
	})
}

// RenderHTML handles GET /api/v1/hookai-pelican-showcase-render/:id?exp=...&sig=...
// Serves standalone artwork HTML for same-origin <iframe sandbox="allow-scripts" src="...">
// with its own strict CSP that allows inline JS animations while blocking all network/external loads.
func (h *PelicanShowcaseHandler) RenderHTML(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	stem := strings.TrimSuffix(id, ".html")
	if !pelicanSafeIDPattern.MatchString(stem) || strings.Contains(id, "..") || strings.ContainsAny(id, `/\`) {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	expStr := strings.TrimSpace(c.Query("exp"))
	sig := strings.TrimSpace(c.Query("sig"))
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || sig == "" || exp < time.Now().Unix() {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	expected := signPelicanRenderToken(stem, exp)
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	htmlStr, err := h.readSafeHTML(stem)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if c.Query("preview") == "1" {
		htmlStr = injectPelicanPreviewFreezeShim(htmlStr)
	}
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("Content-Security-Policy", pelicanRenderCSP)
	c.Header("Cache-Control", "public, max-age=3600, immutable")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlStr))
}
