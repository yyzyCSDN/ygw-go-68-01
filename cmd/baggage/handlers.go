package main

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"baggagesort/internal/model"
	"baggagesort/internal/scan"
	"baggagesort/internal/service"
	"baggagesort/internal/sort"
)

type Handlers struct {
	svc     *service.Service
	console string
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method != method {
		writeError(w, http.StatusMethodNotAllowed, model.ErrMethodNotAllowed)
		return false
	}
	return true
}

func decodeBody(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) ConsolePage(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	data, err := os.ReadFile(h.console)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Handlers) ConsoleAPI(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, h.svc.Console())
}

func (h *Handlers) Flights(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, h.svc.FlightList())
		return
	}
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var flight model.Flight
	if !decodeBody(w, r, &flight) {
		return
	}
	if err := h.svc.RegisterFlight(flight); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, flight)
}

func (h *Handlers) Segments(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, h.svc.SegmentList())
		return
	}
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var segment model.SegmentState
	if !decodeBody(w, r, &segment) {
		return
	}
	if err := h.svc.RegisterSegment(segment); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, segment)
}

func (h *Handlers) BaggageList(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	statusText := r.URL.Query().Get("status")
	carousel := r.URL.Query().Get("carousel")
	flight := r.URL.Query().Get("flight")
	if flight != "" {
		writeJSON(w, http.StatusOK, h.svc.FlightBaggage(flight))
		return
	}
	status, valid := model.ParseStatus(statusText)
	if statusText != "" && !valid {
		writeError(w, http.StatusBadRequest, model.ErrInvalidStatus)
		return
	}
	writeJSON(w, http.StatusOK, h.svc.BaggageQuery(valid, status, carousel))
}

func (h *Handlers) Stats(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, h.svc.SystemStats())
}

func (h *Handlers) Readers(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, h.svc.ReaderList())
}

type scheduleRequest struct {
	Flight string    `json:"flight"`
	Open   time.Time `json:"open"`
	Close  time.Time `json:"close"`
}

func (h *Handlers) Schedule(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, h.svc.ScheduleWindows())
		return
	}
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req scheduleRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := h.svc.SetSchedule(req.Flight, sort.Window{Open: req.Open, Close: req.Close}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"flight": req.Flight})
}

type reconcileRequest struct {
	Expected []string `json:"expected"`
}

func (h *Handlers) Reconcile(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req reconcileRequest
	if !decodeBody(w, r, &req) {
		return
	}
	missing, extra := h.svc.Reconcile(req.Expected)
	writeJSON(w, http.StatusOK, map[string]any{"missing": missing, "extra": extra})
}

type historyRequest struct {
	Baggage string `json:"baggage"`
}

func (h *Handlers) History(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req historyRequest
	if !decodeBody(w, r, &req) {
		return
	}
	writeJSON(w, http.StatusOK, h.svc.History(req.Baggage))
}

func (h *Handlers) Position(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req historyRequest
	if !decodeBody(w, r, &req) {
		return
	}
	position, ok := h.svc.LastPosition(req.Baggage)
	if !ok {
		writeError(w, http.StatusNotFound, model.ErrBaggageNotFound)
		return
	}
	writeJSON(w, http.StatusOK, position)
}

func (h *Handlers) RegisterReader(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var reader scan.Reader
	if !decodeBody(w, r, &reader) {
		return
	}
	h.svc.RegisterReader(reader)
	writeJSON(w, http.StatusOK, reader)
}

type checkinRequest struct {
	Flight string `json:"flight"`
	Tag    string `json:"tag"`
}

func (h *Handlers) CheckIn(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req checkinRequest
	if !decodeBody(w, r, &req) {
		return
	}
	baggage, err := h.svc.CheckIn(req.Flight, req.Tag)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, baggage)
}

func (h *Handlers) Scan(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	processed, err := h.svc.Scan()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"processed": processed})
}

type locateRequest struct {
	Baggage string `json:"baggage"`
}

func (h *Handlers) Locate(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req locateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	result, err := h.svc.Locate(req.Baggage)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type carouselRequest struct {
	Flight   string `json:"flight"`
	Carousel string `json:"carousel"`
}

func (h *Handlers) ChangeCarousel(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req carouselRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := h.svc.ChangeCarousel(req.Flight, req.Carousel); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"flight": req.Flight, "carousel": req.Carousel})
}

type segmentRequest struct {
	Segment int `json:"segment"`
}

func (h *Handlers) SwitchSegment(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req segmentRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := h.svc.SwitchSegment(req.Segment); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"segment": req.Segment})
}

type rerouteRequest struct {
	Action  string `json:"action"`
	Baggage string `json:"baggage"`
}

func (h *Handlers) Reroute(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req rerouteRequest
	if !decodeBody(w, r, &req) {
		return
	}
	switch req.Action {
	case "judge":
		manual, err := h.svc.JudgeReroute()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"manual": manual})
	case "flag":
		if err := h.svc.RouteToReroute(req.Baggage); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"baggage": req.Baggage})
	default:
		writeError(w, http.StatusBadRequest, model.ErrUnknownAction)
	}
}

func (h *Handlers) CompleteReroute(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req locateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := h.svc.CompleteReroute(req.Baggage); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"baggage": req.Baggage})
}

type handoffRequest struct {
	Chute   string   `json:"chute"`
	Baggage []string `json:"baggage"`
}

func (h *Handlers) Handoff(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req handoffRequest
	if !decodeBody(w, r, &req) {
		return
	}
	record, err := h.svc.Handoff(req.Chute, req.Baggage)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (h *Handlers) Recover(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	pending, err := h.svc.Recover()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pending": pending})
}
