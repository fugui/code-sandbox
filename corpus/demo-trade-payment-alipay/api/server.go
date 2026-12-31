package api

import (
	"net/http"

	"demo-trade-payment-alipay/channel"
	"demo-trade-payment-alipay/settlement"
)

// Server 提供支付宝渠道 HTTP 服务。
type Server struct {
	provider *channel.Provider
	billing  *settlement.Client
	mux      *http.ServeMux
}

// NewServer 构造支付服务实例。
func NewServer(provider *channel.Provider, billing *settlement.Client) *Server {
	s := &Server{provider: provider, billing: billing, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/payments/charge", s.handleCharge)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
