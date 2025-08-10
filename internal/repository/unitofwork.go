package repository

import (
	"context"
	"database/sql"
	"github.com/abdelrahman146/iam/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log/slog"
)

// UnitOfWorkService provides methods for managing database transactions and interactions with various repositories.
// It encapsulates a logger, a Gorm database connection, and a Redis client for cohesive operations.
type UnitOfWorkService struct {
	logger *slog.Logger
	db     *gorm.DB
	rdb    *redis.Client
}

// NewUnitOfWorkService creates a new instance of UnitOfWorkService with the provided logger, database, and Redis client.
func NewUnitOfWorkService(logger *slog.Logger, db *gorm.DB, rdb *redis.Client) *UnitOfWorkService {
	return &UnitOfWorkService{
		logger: logger,
		rdb:    rdb,
		db:     db,
	}
}

// Begin starts a new unit of work with the given context and configuration options.
// It initializes a transaction and various repositories for transactional operations.
func (u *UnitOfWorkService) Begin(ctx context.Context, opts ...service.UnitOfWorkOptionFunc) service.UnitOfWork {
	cfg := &service.UnitOfWorkConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	txCfg := &sql.TxOptions{}
	if cfg.Serializable {
		txCfg.Isolation = sql.LevelSerializable
	}
	tx := u.db.WithContext(ctx).Begin(txCfg)
	return &UnitOfWork{
		tx:                     tx,
		subjectRepository:      NewSubjectRepository(u.logger, tx, u.rdb),
		authProviderRepository: NewAuthProviderRepository(u.logger, tx, u.rdb),
		authRepository:         NewAuthRepository(u.logger, tx, u.rdb),
		sessionRepository:      NewSessionRepository(u.logger, tx, u.rdb),
		roleRepository:         NewRoleRepository(u.logger, tx, u.rdb),
		policyRepository:       NewPolicyRepository(u.logger, tx, u.rdb),
		auditRepository:        NewAuditRepository(u.logger, tx, u.rdb),
		eventRepository:        NewEventRepository(u.logger, tx, u.rdb),
	}
}

// UnitOfWork manages a transaction and provides access to various repositories for coordinated operations within a single unit.
type UnitOfWork struct {
	tx                     *gorm.DB
	subjectRepository      service.SubjectRepository
	authProviderRepository service.AuthProviderRepository
	authRepository         service.AuthRepository
	roleRepository         service.RoleRepository
	sessionRepository      service.SessionRepository
	policyRepository       service.PolicyRepository
	auditRepository        service.AuditRepository
	eventRepository        service.EventRepository
}

// Commit commits the current database transaction. Returns an error if the commit operation fails.
func (u *UnitOfWork) Commit() error {
	return u.tx.Commit().Error
}

// Rollback reverts the current database transaction. Returns an error if the rollback operation fails.
func (u *UnitOfWork) Rollback() error {
	return u.tx.Rollback().Error
}

// Subject returns the SubjectRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) Subject() service.SubjectRepository {
	return u.subjectRepository
}

// AuthProvider returns the AuthProviderRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) AuthProvider() service.AuthProviderRepository {
	return u.authProviderRepository
}

// Auth returns the AuthRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) Auth() service.AuthRepository {
	return u.authRepository
}

// Role returns the RoleRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) Role() service.RoleRepository {
	return u.roleRepository
}

// Session returns the SessionRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) Session() service.SessionRepository {
	return u.sessionRepository
}

// Policy returns the PolicyRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) Policy() service.PolicyRepository {
	return u.policyRepository
}

// Audit returns the AuditRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) Audit() service.AuditRepository {
	return u.auditRepository
}

// Event returns the EventRepository instance managed by the UnitOfWork.
func (u *UnitOfWork) Event() service.EventRepository {
	return u.eventRepository
}
