package api

import (
	"encoding/json"
	"net/http"
)

func (s *Server) handleDebit(w http.ResponseWriter, r *http.Request) {
	var req BalanceChangeDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	bal, ok := s.store.Debit(req.UserID, req.AmountCents)
	if !ok {
		http.Error(w, "insufficient balance", http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(BalanceRespDTO{OK: true, BalanceCents: bal}); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}

func (s *Server) handleRefund(w http.ResponseWriter, r *http.Request) {
	var req BalanceChangeDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	bal := s.store.Refund(req.UserID, req.AmountCents)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(BalanceRespDTO{OK: true, BalanceCents: bal}); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}
