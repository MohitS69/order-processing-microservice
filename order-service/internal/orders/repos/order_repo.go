package repos

import (
	"context"
	"order-service/internal/orders/models"
	"sync"
)

type InMemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[string]*models.Order
}

func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders: make(map[string]*models.Order),
	}
}

func (r *InMemoryOrderRepository) Save(ctx context.Context, order *models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[order.ID] = order
	return nil
}

func (r *InMemoryOrderRepository) FindOne(ctx context.Context, order *models.Order) (models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[order.ID]
	if !ok {
		return models.Order{}, nil
	}
	return *o, nil
}

func (r *InMemoryOrderRepository) PlaceOrder(ctx context.Context, order *models.Order) error {
	return r.Save(ctx, order)
}

func (r *InMemoryOrderRepository) FindAll(ctx context.Context, order *models.Order) ([]models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	orders := make([]models.Order, 0, len(r.orders))
	for _, o := range r.orders {
		orders = append(orders, *o)
	}
	return orders, nil
}
