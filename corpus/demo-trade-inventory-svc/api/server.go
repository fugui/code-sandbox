package api

import (
	"net/http"

	"demo-trade-inventory-svc/stock"
)

// Server 提供库存履约 HTTP 接口。
type Server struct {
	wh  *stock.Warehouse
	mux *http.ServeMux
}

// NewServer 构造库存 HTTP 服务。
func NewServer(wh *stock.Warehouse) *Server {
	s := &Server{wh: wh, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/inventory/reserve", s.handleReserve)
	s.mux.HandleFunc("/api/inventory/release", s.handleRelease)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
