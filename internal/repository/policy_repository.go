package repository

import (
	"context"
	"github.com/abdelrahman146/iam/internal/domain"
	"github.com/abdelrahman146/iam/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log/slog"
)

// PolicyRepository provides methods for managing policies in a database and caching system.
type PolicyRepository struct {
	logger *slog.Logger
	db     *gorm.DB
	rdb    *redis.Client
}

func (p *PolicyRepository) Create(ctx context.Context, policy *domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) CreateMany(ctx context.Context, policies []*domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) Update(ctx context.Context, policy *domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) UpdateMany(ctx context.Context, policies []*domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) Delete(ctx context.Context, policy *domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) DeleteMany(ctx context.Context, policies []*domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) FindAndLock(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Policy, error) {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) FindByID(ctx context.Context, tenantID, id string, opts ...service.FetchOption) (*domain.Policy, error) {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) Find(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) ([]*domain.Policy, error) {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) Count(ctx context.Context, tenantID string, opts ...service.ListOptionFunc) (int64, error) {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) FindRolePolicies(ctx context.Context, tenantID, roleID string, opts ...service.FetchOption) ([]*domain.Policy, error) {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) AddPoliciesToRole(ctx context.Context, tenantID, roleID string, policies []*domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) RemovePoliciesFromRole(ctx context.Context, tenantID, roleID string, policies []*domain.Policy) error {
	//TODO implement me
	panic("implement me")
}

func (p *PolicyRepository) FindSubjectPolicies(ctx context.Context, tenantID, subjectID string, opts ...service.FetchOption) ([]*domain.Policy, error) {
	//TODO implement me
	panic("implement me")
}

// NewPolicyRepository initializes and returns a new PolicyRepository instance with the provided logger, database, and Redis client.
func NewPolicyRepository(logger *slog.Logger, db *gorm.DB, rdb *redis.Client) *PolicyRepository {
	return &PolicyRepository{
		logger: logger,
		db:     db,
		rdb:    rdb,
	}
}
