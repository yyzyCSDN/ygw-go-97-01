package main

import (
	"encoding/json"
	"net/http"

	"coalconveyor/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func readJSON(r *http.Request, value any) error {
	return json.NewDecoder(r.Body).Decode(value)
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.console.Summary())
}

type lineRequest struct {
	Line []string `json:"line"`
}

type idsRequest struct {
	IDs []string `json:"ids"`
}

type localRequest struct {
	ID    string `json:"id"`
	Local bool   `json:"local"`
}

type sensorRequest struct {
	BeltID   string `json:"belt_id"`
	SensorID string `json:"sensor_id"`
	Kind     string `json:"kind"`
}

type idRequest struct {
	ID string `json:"id"`
}

func (s *Server) handleLineStart(w http.ResponseWriter, r *http.Request) {
	var req lineRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.console.StartLine(req.Line); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

func (s *Server) handleLineStop(w http.ResponseWriter, r *http.Request) {
	var req idsRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.console.StopLine(req.IDs); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func (s *Server) handleLineAutoStop(w http.ResponseWriter, r *http.Request) {
	var req idsRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.console.AutoStopLine(req.IDs); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "autostop"})
}

func (s *Server) handleSetLocal(w http.ResponseWriter, r *http.Request) {
	var req localRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.console.SetLocal(req.ID, req.Local); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "local"})
}

func (s *Server) handleSensorReport(w http.ResponseWriter, r *http.Request) {
	var req sensorRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.console.ReportSensor(req.BeltID, req.SensorID, model.ParseSensorKind(req.Kind)); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "recorded"})
}

func (s *Server) handleTripReset(w http.ResponseWriter, r *http.Request) {
	var req idRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.console.ResetTrip(req.ID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func (s *Server) handleRecover(w http.ResponseWriter, r *http.Request) {
	var req idsRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.console.Recover(req.IDs); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "recovered"})
}

func (s *Server) handleRotateRecords(w http.ResponseWriter, r *http.Request) {
	if err := s.console.RotateRecords(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rotated"})
}

func (s *Server) handleRecords(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.console.Records(100))
}

func (s *Server) handleAlarms(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.console.Alarms())
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.console.RecentEvents(50))
}
