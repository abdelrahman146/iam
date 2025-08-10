package domain

import (
	"fmt"
	"reflect"
	"time"

	"github.com/jinzhu/inflection"
	"github.com/lucsky/cuid"
	"github.com/samber/lo"

	"github.com/lib/pq"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// BaseModel includes common fields for most tables.
// It uses a BeforeCreate hook to generate prefixed, unique IDs.
type BaseModel struct {
	ID        string    `gorm:"column:id;type:text;primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at;not null" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null" json:"updatedAt"`
}

// BeforeCreate will set a prefixed UUID for the ID field.
func (b *BaseModel) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == "" {
		tableName := tx.Statement.Table
		if tableName == "" {
			tableName = getTableNameFromStruct(b)
		}
		prefix := tableName[:3]
		b.ID = fmt.Sprintf("%s_%s", prefix, cuid.New())
	}
	return
}

// TableName returns a snake_case, plural name of the struct.
func (b *BaseModel) TableName() string {
	return getTableNameFromStruct(b)
}

// getTableNameFromStruct is a helper to centralize the naming logic.
func getTableNameFromStruct(s any) string {
	typeName := reflect.TypeOf(s).Elem().Name()
	snakeCaseName := lo.SnakeCase(typeName)
	pluralName := inflection.Plural(snakeCaseName)

	return pluralName
}

// --- Entities ---

// Subject represents a user or a service principal.
type Subject struct {
	BaseModel
	ExternalID string             `gorm:"column:external_id;uniqueIndex:idx_subject_tenant_external" json:"externalId"`
	TenantID   string             `gorm:"column:tenant_id;type:text;not null;uniqueIndex:idx_subject_tenant_external" json:"tenantId"`
	Status     Status             `gorm:"column:status;type:text;not null" json:"status"`
	Attributes datatypes.JSON     `gorm:"column:attributes;type:jsonb" json:"attributes,omitempty"`
	LastLogin  datatypes.NullTime `gorm:"column:last_login" json:"lastLogin,omitempty"`

	// Relationships
	Auths        []Auth        `json:"auths,omitempty"`
	Sessions     []Session     `json:"sessions,omitempty"`
	SubjectRoles []SubjectRole `json:"subjectRoles,omitempty"`
}

// AuthProvider stores configuration for external identity providers (OIDC, SAML).
type AuthProvider struct {
	BaseModel
	TenantID string               `gorm:"column:tenant_id;type:text;not null;uniqueIndex:idx_authprovider_tenant_name" json:"tenantId"`
	Name     string               `gorm:"column:name;type:text;not null;uniqueIndex:idx_authprovider_tenant_name" json:"name"`
	Status   Status               `gorm:"column:status;type:text;not null" json:"status"`
	Protocol AuthProviderProtocol `gorm:"column:protocol;type:text;not null" json:"protocol"`
	Details  datatypes.JSON       `gorm:"column:details;type:jsonb;not null" json:"details"`
}

// Auth represents a specific authentication method for a subject.
type Auth struct {
	BaseModel
	TenantID           string               `gorm:"column:tenant_id;type:text;not null" json:"tenantId"`
	SubjectID          string               `gorm:"column:subject_id;type:text;not null" json:"subjectId"`
	IdentityProviderID datatypes.NullString `gorm:"column:identity_provider_id;type:text" json:"identityProviderId,omitempty"`
	AuthType           AuthType             `gorm:"column:auth_type;type:text;not null" json:"authType"`
	Status             Status               `gorm:"column:status;type:text;not null" json:"status"`
	Details            datatypes.JSON       `gorm:"column:details;type:jsonb;not null" json:"details"`
	LastUsed           datatypes.NullTime   `gorm:"column:last_used" json:"lastUsed,omitempty"`

	// Relationships
	Subject      Subject      `gorm:"foreignKey:SubjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"subject,omitempty"`
	AuthProvider AuthProvider `gorm:"foreignKey:IdentityProviderID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"authProvider,omitempty"`
}

// Session tracks an active login for a subject.
type Session struct {
	BaseModel
	SubjectID  string               `gorm:"column:subject_id;type:text;not null;index" json:"subjectId"`
	AuthID     string               `gorm:"column:auth_id;type:text;not null" json:"authId"`
	TenantID   string               `gorm:"column:tenant_id;type:text;not null;index" json:"tenantId"`
	Status     Status               `gorm:"column:status;type:text;not null" json:"status"`
	IPAddress  datatypes.NullString `gorm:"column:ip_address;type:text" json:"ipAddress,omitempty"`
	UserAgent  datatypes.JSON       `gorm:"column:user_agent;type:jsonb" json:"userAgent,omitempty"`
	ExpiresAt  time.Time            `gorm:"column:expires_at;not null" json:"expiresAt"`
	LastSeenAt datatypes.NullTime   `gorm:"column:last_seen_at" json:"lastSeenAt,omitempty"`

	// Relationships
	Subject Subject `gorm:"foreignKey:SubjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"subject,omitempty"`
	Auth    Auth    `gorm:"foreignKey:AuthID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"auth,omitempty"`
}

// Role is a collection of policies that can be assigned to subjects.
type Role struct {
	BaseModel
	TenantID     string               `gorm:"column:tenant_id;type:text;not null;uniqueIndex:idx_role_tenant_name" json:"tenantId"`
	ParentRoleID datatypes.NullString `gorm:"column:parent_role_id;type:text" json:"parentRoleId,omitempty"`
	Name         string               `gorm:"column:name;type:text;not null;uniqueIndex:idx_role_tenant_name" json:"name"`
	Description  datatypes.NullString `gorm:"column:description;type:text" json:"description,omitempty"`

	// Relationships
	ParentRole   *Role         `gorm:"foreignKey:ParentRoleID" json:"parentRole,omitempty"`
	ChildRoles   []Role        `gorm:"foreignKey:ParentRoleID" json:"childRoles,omitempty"`
	SubjectRoles []SubjectRole `json:"subjectRoles,omitempty"`
	RolePolicies []RolePolicy  `json:"rolePolicies,omitempty"`
}

// Policy defines a set of permissions.
type Policy struct {
	BaseModel
	TenantID    string               `gorm:"column:tenant_id;type:text;not null;uniqueIndex:idx_policy_tenant_name" json:"tenantId"`
	Name        string               `gorm:"column:name;type:text;not null;uniqueIndex:idx_policy_tenant_name" json:"name"`
	Description datatypes.NullString `gorm:"column:description;type:text" json:"description,omitempty"`
	Effect      PolicyEffect         `gorm:"column:effect;type:text;not null" json:"effect"`
	Actions     pq.StringArray       `gorm:"column:actions;type:text[];not null" json:"actions"`
	Resources   pq.StringArray       `gorm:"column:resources;type:text[];not null" json:"resources"`
	Conditions  datatypes.JSON       `gorm:"column:conditions;type:jsonb" json:"conditions,omitempty"`

	// Relationships
	RolePolicies []RolePolicy `json:"rolePolicies,omitempty"`
}

// --- Junction Tables ---

// SubjectRole links subjects to roles (many-to-many).
type SubjectRole struct {
	SubjectID    string               `gorm:"column:subject_id;type:text;primaryKey" json:"subjectId"`
	RoleID       string               `gorm:"column:role_id;type:text;primaryKey" json:"roleId"`
	AssignedByID datatypes.NullString `gorm:"column:assigned_by_id;type:text" json:"assignedById,omitempty"` // Nullable for system assignments
	AssignedAt   time.Time            `gorm:"column:assigned_at;not null" json:"assignedAt"`

	// Relationships
	Subject    Subject `gorm:"foreignKey:SubjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"subject,omitempty"`
	Role       Role    `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"role,omitempty"`
	AssignedBy Subject `gorm:"foreignKey:AssignedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"assignedBy,omitempty"`
}

// RolePolicy links roles to policies (many-to-many).
type RolePolicy struct {
	RoleID       string               `gorm:"column:role_id;type:text;primaryKey" json:"roleId"`
	PolicyID     string               `gorm:"column:policy_id;type:text;primaryKey" json:"policyId"`
	AssignedByID datatypes.NullString `gorm:"column:assigned_by_id;type:text" json:"assignedById,omitempty"` // Nullable for system assignments
	AssignedAt   time.Time            `gorm:"column:assigned_at;not null" json:"assignedAt"`

	// Relationships
	Role       Role    `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"role,omitempty"`
	Policy     Policy  `gorm:"foreignKey:PolicyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"policy,omitempty"`
	AssignedBy Subject `gorm:"foreignKey:AssignedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"assignedBy,omitempty"`
}

// --- Logging & Auditing Tables ---

// Event is a record of a significant occurrence in the system.
type Event struct {
	BaseModel
	ID          string         `gorm:"column:id;type:text;primaryKey" json:"id"`
	TenantID    string         `gorm:"column:tenant_id;type:text;not null;index" json:"tenantId"`
	SubjectID   string         `gorm:"column:subject_id;type:text;index" json:"subjectId,omitempty"`
	EventName   string         `gorm:"column:event_name;type:text;not null" json:"eventName"`
	Details     datatypes.JSON `gorm:"column:details;type:jsonb" json:"details,omitempty"`
	CreatedAt   time.Time      `gorm:"column:created_at;not null" json:"createdAt"`
	IsPublished bool           `gorm:"column:is_published;default:false" json:"isPublished"`
}

// Audit logs all data changes within the auth system.
type Audit struct {
	BaseModel
	ID         string          `gorm:"column:id;type:text;primaryKey" json:"id"`
	TenantID   string          `gorm:"column:tenant_id;type:text;not null;index" json:"tenantId"`
	Resource   string          `gorm:"column:resource;type:text;not null" json:"resource"`
	ResourceID string          `gorm:"column:resource_id;type:text;not null" json:"resourceId"`
	ActorID    string          `gorm:"column:actor_id;type:text;index" json:"actorId,omitempty"`
	ChangeType AuditChangeType `gorm:"column:change_type;type:text;not null" json:"changeType"`
	Diff       datatypes.JSON  `gorm:"column:diff;type:jsonb" json:"diff,omitempty"`
	CreatedAt  time.Time       `gorm:"column:created_at;not null" json:"createdAt"`
}

var Models = []interface{}{Subject{}, AuthProvider{}, Auth{}, Session{}, Role{}, Policy{}, SubjectRole{}, RolePolicy{}, Event{}, Audit{}}
