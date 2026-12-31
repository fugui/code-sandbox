package order

import (
	"fmt"
	"sync/atomic"

	"demo-trade-order-gateway/clients"
)

// Order 描述一笔交易订单。
type Order struct {
	ID      string
	UserID  string
	SKUID   string
	Qty     int
	Channel string
	TxID    string
	Status  string
}

// Service 编排订单创建、风控检查、库存预占、账户扣款与支付路由。
type Service struct {
	account   *clients.AccountClient
	inventory *clients.InventoryClient
	payment   *clients.PaymentClient
	risk      *clients.RiskClient
	cache     *Cache
	seq       atomic.Int64
}

// NewService 构造订单编排服务。
func NewService(acc *clients.AccountClient, inv *clients.InventoryClient, pay *clients.PaymentClient, risk *clients.RiskClient) *Service {
	return &Service{
		account:   acc,
		inventory: inv,
		payment:   pay,
		risk:      risk,
		cache:     NewCache(),
	}
}

// PlaceOrder 执行下单主流程并在失败时补偿回滚。
func (s *Service) PlaceOrder(userID, skuID string, qty int, channel string) (*Order, error) {
	if qty <= 0 {
		return nil, fmt.Errorf("invalid quantity: %d", qty)
	}
	price, ok := s.inventory.Reserve(skuID, qty)
	if !ok {
		return nil, fmt.Errorf("insufficient stock for %s", skuID)
	}
	total := price * int64(qty)
	if !s.risk.Allow(userID, total) {
		s.inventory.Release(skuID, qty)
		return nil, fmt.Errorf("risk rejected for %s", userID)
	}
	if !s.account.Debit(userID, total) {
		s.inventory.Release(skuID, qty)
		return nil, fmt.Errorf("insufficient balance for %s", userID)
	}
	orderID := fmt.Sprintf("ORD-%06d", s.seq.Add(1))
	txID, err := s.payment.Charge(channel, orderID, total)
	if err != nil {
		s.account.Refund(userID, total)
		s.inventory.Release(skuID, qty)
		return nil, err
	}
	ord := &Order{
		ID:      orderID,
		UserID:  userID,
		SKUID:   skuID,
		Qty:     qty,
		Channel: channel,
		TxID:    txID,
		Status:  "PAID",
	}
	s.cache.PutSafe(ord)
	return ord, nil
}
