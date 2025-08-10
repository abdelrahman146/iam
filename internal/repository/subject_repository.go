package repository

import (
	"context"
	"github.com/abdelrahman146/iam/internal/domain"
	"github.com/abdelrahman146/iam/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log/slog"
)

// SubjectRepository provides methods for performing CRUD operations and querying for Subject entities.
// It uses a database and caching layer for storing and managing subject data efficiently.
// The type is initialized with a logger, database connection, and Redis client instance.
type SubjectRepository struct {
	logger *slog.Logger
	db     *gorm.DB
	rdb    *redis.Client
}

func (s *SubjectRepository) Create(ctx context.Context, subject *domain.Subject) error {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) CreateMany(ctx context.Context, subjects []*domain.Subject) error {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) Update(ctx context.Context, subject *domain.Subject) error {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) UpdateMany(ctx context.Context, subjects []*domain.Subject) error {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) Delete(ctx context.Context, subject *domain.Subject) error {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) DeleteMany(ctx context.Context, subjects []*domain.Subject) error {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) FindAndLock(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Subject, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) FindByID(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Subject, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) FindByExternalID(ctx context.Context, tenantID, externalID string, opts ...service.FetchOption) (*domain.Subject, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) Find(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) ([]*domain.Subject, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SubjectRepository) Count(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) (int64, error) {
	//TODO implement me
	panic("implement me")
}

// NewSubjectRepository initializes and returns a new instance of SubjectRepository with the provided logger, database, and Redis client.
func NewSubjectRepository(logger *slog.Logger, db *gorm.DB, rdb *redis.Client) *SubjectRepository {
	return &SubjectRepository{
		logger: logger,
		db:     db,
		rdb:    rdb,
	}
}

// implement the service.SubjectRepository interface
