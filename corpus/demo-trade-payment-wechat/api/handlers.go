package api

import (
	"encoding/json"
	"net/http"
)

func (s *Server) handleCharge(w http.ResponseWriter, r *http.Request) {
	var req ChargeDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	txID, err := s.provider.Charge(req.OrderID, req.AmountCents)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	_ = s.billing.ReportCharge(req.OrderID, req.AmountCents)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(ChargeRespDTO{TxID: txID, Paid: true}); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}
