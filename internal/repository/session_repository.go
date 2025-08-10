package repository

import (
	"context"
	"github.com/abdelrahman146/iam/internal/domain"
	"github.com/abdelrahman146/iam/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log/slog"
)

type SessionRepository struct {
	logger *slog.Logger
	db     *gorm.DB
	rdb    *redis.Client
}

func (s *SessionRepository) Create(ctx context.Context, session *domain.Session) error {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) CreateMany(ctx context.Context, sessions []*domain.Session) error {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) Update(ctx context.Context, session *domain.Session) error {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) UpdateMany(ctx context.Context, sessions []*domain.Session) error {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) Delete(ctx context.Context, session *domain.Session) error {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) DeleteMany(ctx context.Context, sessions []*domain.Session) error {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) FindAndLock(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Session, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) FindByID(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Session, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) FindBySubjectIdAndAuthType(ctx context.Context, tenantID, subjectID string, authType domain.AuthType, opts ...service.FetchOption) (*domain.Session, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) FindBySubjectId(ctx context.Context, tenantID, subjectID string, opts ...service.FetchOption) ([]*domain.Session, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) Find(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) ([]*domain.Session, error) {
	//TODO implement me
	panic("implement me")
}

func (s *SessionRepository) Count(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) (int64, error) {
	//TODO implement me
	panic("implement me")
}

// NewSessionRepository initializes and returns a new instance of SessionRepository with the provided logger, database, and Redis client.
func NewSessionRepository(logger *slog.Logger, db *gorm.DB, rdb *redis.Client) *SessionRepository {
	return &SessionRepository{
		logger: logger,
		db:     db,
		rdb:    rdb,
	}
}
