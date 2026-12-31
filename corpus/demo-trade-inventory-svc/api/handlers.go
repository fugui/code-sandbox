package api

import (
	"encoding/json"
	"net/http"
)

func (s *Server) handleReserve(w http.ResponseWriter, r *http.Request) {
	var req StockDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	price, ok := s.wh.Reserve(req.SKUID, req.Quantity)
	if !ok {
		http.Error(w, "insufficient stock", http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(StockRespDTO{OK: true, UnitPriceCents: price}); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}

func (s *Server) handleRelease(w http.ResponseWriter, r *http.Request) {
	var req StockDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	s.wh.Release(req.SKUID, req.Quantity)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(StockRespDTO{OK: true}); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}
