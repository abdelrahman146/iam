package repository

import (
	"context"
	"github.com/abdelrahman146/iam/internal/domain"
	"github.com/abdelrahman146/iam/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log/slog"
)

// EventRepository provides methods for managing event records in the database and caching layers.
type EventRepository struct {
	logger *slog.Logger
	db     *gorm.DB
	rdb    *redis.Client
}

func (e *EventRepository) Create(ctx context.Context, event *domain.Event) error {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) CreateMany(ctx context.Context, events []*domain.Event) error {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) Update(ctx context.Context, event *domain.Event) error {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) UpdateMany(ctx context.Context, events []*domain.Event) error {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) Delete(ctx context.Context, event *domain.Event) error {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) DeleteMany(ctx context.Context, events []*domain.Event) error {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) FindAndLock(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Event, error) {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) FindByID(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Event, error) {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) Find(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) ([]*domain.Event, error) {
	//TODO implement me
	panic("implement me")
}

func (e *EventRepository) Count(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) (int64, error) {
	//TODO implement me
	panic("implement me")
}

// NewEventRepository initializes and returns a new instance of EventRepository with the provided logger, database, and Redis client.
func NewEventRepository(logger *slog.Logger, db *gorm.DB, rdb *redis.Client) *EventRepository {
	return &EventRepository{
		logger: logger,
		db:     db,
		rdb:    rdb,
	}
}
