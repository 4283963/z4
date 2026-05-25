package http

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"

	"noodle-core/internal/store"
)

type Handler struct {
	boxID string
	st    *store.Store
}

func NewHandler(boxID string, st *store.Store) *Handler {
	return &Handler{boxID: boxID, st: st}
}

type apiResponse struct {
	OK    bool        `json:"ok"`
	Error string      `json:"error,omitempty"`
	Data  interface{} `json:"data,omitempty"`
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/health", h.handleHealth)
	mux.HandleFunc("/api/sensors", h.handleListSensors)
	mux.HandleFunc("/api/readings/latest", h.handleGetAllLatest)
	mux.HandleFunc("/api/readings/", h.handleReadingBySensor)
	mux.HandleFunc("/api/drying-progress", h.handleDryingProgress)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Error: "method not allowed"})
		return
	}
	if err := h.st.Ping(r.Context()); err != nil {
		h.writeJSON(w, http.StatusServiceUnavailable, apiResponse{OK: false, Error: "redis unavailable"})
		return
	}
	h.writeJSON(w, http.StatusOK, apiResponse{OK: true})
}

func (h *Handler) handleListSensors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Error: "method not allowed"})
		return
	}
	ids, err := h.st.ListSensors(r.Context(), h.boxID)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Error: err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: ids})
}

func (h *Handler) handleGetAllLatest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Error: "method not allowed"})
		return
	}
	readings, err := h.st.GetAllLatest(r.Context(), h.boxID)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Error: err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: readings})
}

func (h *Handler) handleReadingBySensor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Error: "method not allowed"})
		return
	}

	parts := splitPath(r.URL.Path)
	if len(parts) < 4 {
		h.writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Error: "missing sensor id"})
		return
	}

	sensorID, err := strconv.ParseUint(parts[3], 10, 32)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Error: "invalid sensor id"})
		return
	}

	action := ""
	if len(parts) >= 5 {
		action = parts[4]
	}

	switch action {
	case "history":
		limit := int64(100)
		if l := r.URL.Query().Get("limit"); l != "" {
			if v, err := strconv.ParseInt(l, 10, 64); err == nil && v > 0 {
				limit = v
			}
		}
		history, err := h.st.GetHistory(r.Context(), h.boxID, uint32(sensorID), limit)
		if err != nil {
			h.writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Error: err.Error()})
			return
		}
		h.writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: history})
	default:
		rd, err := h.st.GetLatest(r.Context(), h.boxID, uint32(sensorID))
		if err != nil {
			h.writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Error: err.Error()})
			return
		}
		if rd == nil {
			h.writeJSON(w, http.StatusNotFound, apiResponse{OK: false, Error: "not found"})
			return
		}
		h.writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: rd})
	}
}

func splitPath(p string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(p); i++ {
		if p[i] == '/' {
			if start < i {
				parts = append(parts, p[start:i])
			}
			start = i + 1
		}
	}
	if start < len(p) {
		parts = append(parts, p[start:])
	}
	return parts
}

const (
	targetHumidityPct = 14.0
	windowHours       = 2
	minDataPoints     = 4
)

type DryingProgress struct {
	RemainingMinutes int     `json:"remaining_minutes"`
	CurrentHumidity  float32 `json:"current_humidity"`
	TargetHumidity   float32 `json:"target_humidity"`
	DeclineRate      float64 `json:"decline_rate_pct_per_hour"`
	Confidence       string  `json:"confidence"`
	SensorCount      int     `json:"sensor_count"`
	EtaMsg           string  `json:"eta_msg"`
}

func (h *Handler) handleDryingProgress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		h.writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Error: "method not allowed"})
		return
	}

	ctx := r.Context()
	windowMs := uint64(windowHours * 3600 * 1000)
	allHistory, err := h.st.GetAllHistoryWithin(ctx, h.boxID, windowMs)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Error: err.Error()})
		return
	}

	var (
		totalDecline   float64
		totalDuration  float64
		sensorCount    int
		currentHumid   float64
		currentHumidCt int
	)

	for _, sh := range allHistory {
		if len(sh.Points) < minDataPoints {
			continue
		}
		first := sh.Points[0]
		last := sh.Points[len(sh.Points)-1]
		durationHours := float64(last.TimestampMs-first.TimestampMs) / 3_600_000.0
		if durationHours <= 0 {
			continue
		}
		decline := float64(first.HumidityPct) - float64(last.HumidityPct)
		if decline <= 0 {
			continue
		}
		totalDecline += decline
		totalDuration += durationHours
		currentHumid += float64(last.HumidityPct)
		currentHumidCt++
		sensorCount++
	}

	if sensorCount == 0 || totalDuration == 0 {
		prog := DryingProgress{
			RemainingMinutes: -1,
			CurrentHumidity:  0,
			TargetHumidity:   targetHumidityPct,
			DeclineRate:      0,
			Confidence:       "low",
			SensorCount:      sensorCount,
			EtaMsg:           "数据不足，无法测算",
		}
		h.writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: prog})
		return
	}

	avgDeclineRate := totalDecline / totalDuration
	avgCurrentHumidity := float32(currentHumid / float64(currentHumidCt))

	remaining := float64(avgCurrentHumidity) - targetHumidityPct
	if remaining <= 0 {
		prog := DryingProgress{
			RemainingMinutes: 0,
			CurrentHumidity:  avgCurrentHumidity,
			TargetHumidity:   targetHumidityPct,
			DeclineRate:      avgDeclineRate,
			Confidence:       "high",
			SensorCount:      sensorCount,
			EtaMsg:           "面条已干透，可以出锅！",
		}
		h.writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: prog})
		return
	}

	remainingHours := remaining / avgDeclineRate
	remainingMinutes := int(math.Round(remainingHours * 60))

	confidence := "low"
	if sensorCount >= 6 {
		confidence = "high"
	} else if sensorCount >= 3 {
		confidence = "medium"
	}

	hours := remainingMinutes / 60
	mins := remainingMinutes % 60
	var etaMsg string
	if hours > 0 {
		etaMsg = "大约还需 " + strconv.Itoa(hours) + " 小时 " + strconv.Itoa(mins) + " 分钟"
	} else {
		etaMsg = "大约还需 " + strconv.Itoa(mins) + " 分钟"
	}

	prog := DryingProgress{
		RemainingMinutes: remainingMinutes,
		CurrentHumidity:  avgCurrentHumidity,
		TargetHumidity:   targetHumidityPct,
		DeclineRate:      avgDeclineRate,
		Confidence:       confidence,
		SensorCount:      sensorCount,
		EtaMsg:           etaMsg,
	}
	h.writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: prog})
}
