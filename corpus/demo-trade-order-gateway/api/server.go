package api

import (
	"net/http"

	"demo-trade-order-gateway/order"
)

// Server 提供订单网关 HTTP 服务。
type Server struct {
	svc *order.Service
	mux *http.ServeMux
}

// NewServer 构造订单网关 HTTP 服务。
func NewServer(svc *order.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/orders", s.handleCreateOrder)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
