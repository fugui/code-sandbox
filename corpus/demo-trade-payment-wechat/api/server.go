package api

import (
	"net/http"

	"demo-trade-payment-wechat/channel"
	"demo-trade-payment-wechat/settlement"
)

// Server 提供微信支付渠道 HTTP 服务。
type Server struct {
	provider *channel.Provider
	billing  *settlement.Client
	mux      *http.ServeMux
}

// NewServer 构造微信支付服务实例。
func NewServer(provider *channel.Provider, billing *settlement.Client) *Server {
	s := &Server{provider: provider, billing: billing, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/payments/charge", s.handleCharge)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
