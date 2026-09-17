package memory

import (
	"context"
	"sync"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

type ResourceRepository struct {
	mu        sync.RWMutex
	resources map[booking.ResourceID]*booking.Resource
}

func NewResourceRepository() *ResourceRepository {
	return &ResourceRepository{resources: make(map[booking.ResourceID]*booking.Resource)}
}

func (r *ResourceRepository) Add(res *booking.Resource) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.resources[res.ID()] = res
}

func (r *ResourceRepository) OfID(_ context.Context, id booking.ResourceID) (*booking.Resource, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.resources[id], nil
}

func (r *ResourceRepository) All(_ context.Context) ([]*booking.Resource, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*booking.Resource, 0, len(r.resources))
	for _, res := range r.resources {
		result = append(result, res)
	}
	return result, nil
}
