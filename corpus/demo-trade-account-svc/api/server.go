package api

import (
	"net/http"

	"demo-trade-account-svc/ledger"
)

// Server 提供账户资产 HTTP 接口。
type Server struct {
	store *ledger.Store
	mux   *http.ServeMux
}

// NewServer 构造账户 HTTP 服务。
func NewServer(store *ledger.Store) *Server {
	s := &Server{store: store, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/accounts/debit", s.handleDebit)
	s.mux.HandleFunc("/api/accounts/refund", s.handleRefund)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
