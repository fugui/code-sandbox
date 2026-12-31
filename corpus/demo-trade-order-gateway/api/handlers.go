package api

import (
	"encoding/json"
	"net/http"
)

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req CreateOrderDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	ord, err := s.svc.PlaceOrder(req.UserID, req.SKUID, req.Quantity, req.Channel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(OrderResponseDTO{
		OrderID: ord.ID,
		Status:  ord.Status,
		TxID:    ord.TxID,
	}); err != nil {
		http.Error(w, "encode failed", http.StatusInternalServerError)
	}
}
