package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"bond-wi/internal/bond"
)

type Server struct {
	httpServer *http.Server
	addr       string
}

func New(addr string) *Server {
	mux := http.NewServeMux()
	s := &Server{
		httpServer: &http.Server{
			Handler:      mux,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		addr: addr,
	}
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/api/work", s.handleWork)
	mux.HandleFunc("/api/invert", s.handleInvert)
	mux.HandleFunc("/api/compare", s.handleCompare)
	mux.HandleFunc("/api/density", s.handleDensity)
	return s
}

func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.addr, err)
	}
	s.httpServer.Addr = ln.Addr().String()
	return s.httpServer.Serve(ln)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type workRequest struct {
	WorkIndex float64 `json:"workIndex"`
	FeedUm    float64 `json:"feedUm"`
	ProductUm float64 `json:"productUm"`
}

type workResponse struct {
	Work             float64 `json:"work"`
	ReductionRatio   float64 `json:"reductionRatio"`
	PercentReduction float64 `json:"percentReduction"`
}

func (s *Server) handleWork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req workRequest
	if err := readBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.WorkIndex <= 0 || req.FeedUm <= 0 || req.ProductUm <= 0 {
		writeErr(w, http.StatusUnprocessableEntity, "all values must be positive")
		return
	}
	if req.ProductUm >= req.FeedUm {
		writeErr(w, http.StatusUnprocessableEntity, "product must be finer than feed")
		return
	}
	energy := bond.Work(req.WorkIndex, req.FeedUm, req.ProductUm)
	writeOK(w, workResponse{
		Work:             energy,
		ReductionRatio:   bond.ReductionRatio(req.FeedUm, req.ProductUm),
		PercentReduction: bond.PercentageReduction(req.FeedUm, req.ProductUm),
	})
}

type invertRequest struct {
	Work      float64 `json:"work"`
	FeedUm    float64 `json:"feedUm"`
	ProductUm float64 `json:"productUm"`
}

func (s *Server) handleInvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req invertRequest
	if err := readBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Work <= 0 || req.FeedUm <= 0 || req.ProductUm <= 0 {
		writeErr(w, http.StatusUnprocessableEntity, "all values must be positive")
		return
	}
	wi, err := bond.InvertWorkIndex(req.Work, req.FeedUm, req.ProductUm)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeOK(w, map[string]float64{"workIndex": wi})
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if err := abortCompareContext(); err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	var req workRequest
	if err := readBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.WorkIndex <= 0 || req.FeedUm <= 0 || req.ProductUm <= 0 {
		writeErr(w, http.StatusUnprocessableEntity, "all values must be positive")
		return
	}
	cmp := bond.Compare(req.WorkIndex, req.FeedUm, req.ProductUm)
	writeOK(w, cmp)
}

type densityRequest struct {
	WorkIndex   float64 `json:"workIndex"`
	FeedUm      float64 `json:"feedUm"`
	ProductUm   float64 `json:"productUm"`
	DensityTPM3 float64 `json:"densityTPerM3"`
}

func (s *Server) handleDensity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req densityRequest
	if err := readBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.WorkIndex <= 0 || req.FeedUm <= 0 || req.ProductUm <= 0 || req.DensityTPM3 <= 0 {
		writeErr(w, http.StatusUnprocessableEntity, "all values must be positive")
		return
	}
	energy := bond.Work(req.WorkIndex, req.FeedUm, req.ProductUm)
	volEnergy := energy * req.DensityTPM3
	writeOK(w, map[string]float64{
		"kwhPerTonne":      energy,
		"kwhPerCubicMeter": volEnergy,
		"densityTPerM3":    req.DensityTPM3,
	})
}

func readBody(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return fmt.Errorf("empty body")
	}
	return json.Unmarshal(body, v)
}

func writeOK(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
