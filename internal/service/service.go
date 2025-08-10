package service

import (
	"context"
	"github.com/abdelrahman146/iam/internal/domain"
)

// --- Repositories ---

// SubjectRepository defines an interface for managing Subject entities in a data store.
// It provides methods for CRUD operations, querying, and counting Subject records.
// Includes support for filtering, pagination, and option-based configurations.
type SubjectRepository interface {
	Create(ctx context.Context, subject *domain.Subject) error
	CreateMany(ctx context.Context, subjects []*domain.Subject) error
	Update(ctx context.Context, subject *domain.Subject) error
	UpdateMany(ctx context.Context, subjects []*domain.Subject) error
	Delete(ctx context.Context, subject *domain.Subject) error
	DeleteMany(ctx context.Context, subjects []*domain.Subject) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Subject, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Subject, error)
	FindByExternalID(ctx context.Context, tenantID, externalID string, opts ...FetchOption) (*domain.Subject, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.Subject, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)
}

// AuthRepository defines an interface for managing Auth entities in a data store.
// It includes methods for CRUD operations, querying, and counting Auth records.
// Provides support for filtering, pagination, and option-based configurations.
type AuthRepository interface {
	Create(ctx context.Context, auth *domain.Auth) error
	CreateMany(ctx context.Context, auths []*domain.Auth) error
	Update(ctx context.Context, auth *domain.Auth) error
	UpdateMany(ctx context.Context, auths []*domain.Auth) error
	Delete(ctx context.Context, auth *domain.Auth) error
	DeleteMany(ctx context.Context, auths []*domain.Auth) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Auth, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Auth, error)
	FindBySubjectIdAndAuthType(ctx context.Context, tenantID, subjectID string, authType domain.AuthType, opts ...FetchOption) (*domain.Auth, error)
	FindBySubjectId(ctx context.Context, tenantID, subjectID string) ([]*domain.Auth, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.Auth, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)
}

// AuthProviderRepository defines an interface for managing AuthProvider entities in a data store.
// It includes methods for CRUD operations, querying, and counting AuthProvider records.
// Supports handling multiple records at once and specialized options for filtering and fetching data.
type AuthProviderRepository interface {
	Create(ctx context.Context, auth *domain.AuthProvider) error
	CreateMany(ctx context.Context, auths []*domain.AuthProvider) error
	Update(ctx context.Context, auth *domain.AuthProvider) error
	UpdateMany(ctx context.Context, auths []*domain.AuthProvider) error
	Delete(ctx context.Context, auth *domain.AuthProvider) error
	DeleteMany(ctx context.Context, auths []*domain.AuthProvider) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.AuthProvider, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.AuthProvider, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.AuthProvider, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)
}

// SessionRepository provides methods for CRUD operations and querying on Session entities in a data store.
// Supports filtering, pagination, locking, and handling multiple Sessions simultaneously.
// Includes options for fetching related data and counting records.
type SessionRepository interface {
	Create(ctx context.Context, session *domain.Session) error
	CreateMany(ctx context.Context, sessions []*domain.Session) error
	Update(ctx context.Context, session *domain.Session) error
	UpdateMany(ctx context.Context, sessions []*domain.Session) error
	Delete(ctx context.Context, session *domain.Session) error
	DeleteMany(ctx context.Context, sessions []*domain.Session) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Session, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Session, error)
	FindBySubjectIdAndAuthType(ctx context.Context, tenantID, subjectID string, authType domain.AuthType, opts ...FetchOption) (*domain.Session, error)
	FindBySubjectId(ctx context.Context, tenantID, subjectID string, opts ...FetchOption) ([]*domain.Session, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.Session, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)
}

// RoleRepository defines methods for managing Role entities in a data store.
// It includes operations for creating, updating, deleting, querying, and counting roles.
// Provides support for managing roles associated with subjects and advanced retrieval options.
type RoleRepository interface {
	Create(ctx context.Context, role *domain.Role) error
	CreateMany(ctx context.Context, roles []*domain.Role) error
	Update(ctx context.Context, role *domain.Role) error
	UpdateMany(ctx context.Context, roles []*domain.Role) error
	Delete(ctx context.Context, role *domain.Role) error
	DeleteMany(ctx context.Context, roles []*domain.Role) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Role, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Role, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.Role, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)

	FindSubjectRoles(ctx context.Context, tenantID, subjectID string, opts ...FetchOption) ([]*domain.Role, error)
	AddRolesToSubject(ctx context.Context, tenantID, subjectID string, roles []*domain.Role) error
	RemoveRolesFromSubject(ctx context.Context, tenantID, subjectID string, roles []*domain.Role) error
}

// PolicyRepository defines methods for managing policies in a data store.
// It includes CRUD operations, querying, counting, and managing relationships with roles and subjects.// PolicyRepository defines an interface for managing Policy entities in a data store.
// It provides methods for CRUD operations, querying, locking, and counting Policy records.
// Supports batch operations, role-policy associations, subject-policy associations, and flexible query options.
type PolicyRepository interface {
	Create(ctx context.Context, policy *domain.Policy) error
	CreateMany(ctx context.Context, policies []*domain.Policy) error
	Update(ctx context.Context, policy *domain.Policy) error
	UpdateMany(ctx context.Context, policies []*domain.Policy) error
	Delete(ctx context.Context, policy *domain.Policy) error
	DeleteMany(ctx context.Context, policies []*domain.Policy) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Policy, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Policy, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.Policy, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)

	FindRolePolicies(ctx context.Context, tenantID, roleID string, opts ...FetchOption) ([]*domain.Policy, error)
	AddPoliciesToRole(ctx context.Context, tenantID, roleID string, policies []*domain.Policy) error
	RemovePoliciesFromRole(ctx context.Context, tenantID, roleID string, policies []*domain.Policy) error
	FindSubjectPolicies(ctx context.Context, tenantID, subjectID string, opts ...FetchOption) ([]*domain.Policy, error)
}

// EventRepository defines an interface for managing Event entities in a data store.
// It supports CRUD operations, querying with filters and options, counting, and locking records.
type EventRepository interface {
	Create(ctx context.Context, event *domain.Event) error
	CreateMany(ctx context.Context, events []*domain.Event) error
	Update(ctx context.Context, event *domain.Event) error
	UpdateMany(ctx context.Context, events []*domain.Event) error
	Delete(ctx context.Context, event *domain.Event) error
	DeleteMany(ctx context.Context, events []*domain.Event) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Event, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Event, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.Event, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)
}

// AuditRepository defines an interface for managing Audit entities in a data store.
// It provides methods for creating, updating, deleting, querying, and counting Audit records.
// Includes support for handling multiple records, filtering, pagination, and locking.
type AuditRepository interface {
	Create(ctx context.Context, auditLog *domain.Audit) error
	CreateMany(ctx context.Context, auditLogs []*domain.Audit) error
	Update(ctx context.Context, auditLog *domain.Audit) error
	UpdateMany(ctx context.Context, auditLogs []*domain.Audit) error
	Delete(ctx context.Context, auditLog *domain.Audit) error
	DeleteMany(ctx context.Context, auditLogs []*domain.Audit) error
	FindAndLock(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Audit, error)
	FindByID(ctx context.Context, tenantID, id string, opts ...FetchOption) (*domain.Audit, error)
	Find(ctx context.Context, tenantID string, opts ...ListOptionFunc) ([]*domain.Audit, error)
	Count(ctx context.Context, tenantID string, opts ...ListOptionFunc) (int64, error)
}

// --- Unit of Work ---

// UnitOfWorkConfig represents the configuration for a unit of work execution.
// The Serializable field determines if the unit of work should operate in a Serializable mode.
type UnitOfWorkConfig struct {
	Serializable bool
}

// UnitOfWorkOptionFunc defines a function type used to configure UnitOfWorkConfig within a unit of work execution.
type UnitOfWorkOptionFunc func(*UnitOfWorkConfig)

// WithSerializable sets the UnitOfWorkConfig to operate in Serializable mode by enabling the Serializable flag.
func WithSerializable() UnitOfWorkOptionFunc {
	return func(cfg *UnitOfWorkConfig) {
		cfg.Serializable = true
	}
}

// UnitOfWork defines an interface for managing transactional operations and multiple repositories cohesively.
// Includes methods for committing, rolling back, and accessing specialized repository interfaces.
type UnitOfWork interface {
	Commit() error
	Rollback() error
	Subject() SubjectRepository
	Auth() AuthRepository
	AuthProvider() AuthProviderRepository
	Session() SessionRepository
	Role() RoleRepository
	Policy() PolicyRepository
	Event() EventRepository
	Audit() AuditRepository
}

// UnitOfWorkService defines an interface for creating and managing units of work with optional configurations.
type UnitOfWorkService interface {
	Begin(ctx context.Context, opts ...UnitOfWorkOptionFunc) (UnitOfWork, error)
}

// --- List Config ---

// ListConfig defines parameters for configuring list operations, including pagination, filtering, and data preloading.
type ListConfig struct {
	offset  int64
	limit   int64
	filter  []ListFilter
	preload []interface{}
}

// ListFilter represents a single filtering condition with a field, a value, and a SQL operator.
type ListFilter struct {
	field string
	value any
	op    string // sql operators only
}

// ListOptionFunc defines a functional option type for configuring list operations via a ListConfig instance.
type ListOptionFunc func(listConfig *ListConfig)

// WithPagination applies pagination to a ListConfig by setting the specified offset and limit values.
func WithPagination(offset int64, limit int64) ListOptionFunc {
	return func(cfg *ListConfig) {
		cfg.offset = offset
		cfg.limit = limit
	}
}

// WithListFilter appends a filtering condition to the ListConfig's filter list using the specified field, value, and operator.
func WithListFilter(field string, value any, op string) ListOptionFunc {
	return func(cfg *ListConfig) {
		cfg.filter = append(cfg.filter, ListFilter{field, value, op})
	}
}

// WithListPreload appends a list of entities to be preloaded to the preload configuration of ListConfig.
func WithListPreload(entities ...interface{}) ListOptionFunc {
	return func(cfg *ListConfig) {
		cfg.preload = append(cfg.preload, entities...)
	}
}

// WithListPreLoadAll is a ListOptionFunc that preloads all associated relations by appending "*" to the preload list.
func WithListPreLoadAll() ListOptionFunc {
	return func(cfg *ListConfig) {
		cfg.preload = append(cfg.preload, "*")
	}
}

// --- Fetch Config ---

// FetchOption defines configuration options for fetching entities, including preloading associated entities or properties.
type FetchOption struct {
	preload []interface{}
}

// FetchOptionFunc is a function type used to configure FetchOption by modifying its properties.
type FetchOptionFunc func(opt *FetchOption)

// WithFetchPreload specifies entities to preload during a fetch operation by appending them to the FetchOption configuration.
func WithFetchPreload(entities ...interface{}) FetchOptionFunc {
	return func(cfg *FetchOption) {
		cfg.preload = append(cfg.preload, entities...)
	}
}

// WithFetchPreloadAll returns a FetchOptionFunc that modifies FetchOption to preload all associated entities or properties.
func WithFetchPreloadAll() FetchOptionFunc {
	return func(cfg *FetchOption) {
		cfg.preload = append(cfg.preload, "*")
	}
}
