package domain

import (
	"database/sql/driver"
	"fmt"
)

// Generic Enum Type Implementation
type enum string

func (e *enum) Scan(value interface{}) error {
	*e = enum(fmt.Sprintf("%s", value))
	return nil
}

func (e enum) Value() (driver.Value, error) {
	return string(e), nil
}

func (e enum) MarshalJSON() ([]byte, error) {
	return []byte(`"` + string(e) + `"`), nil
}

// Status Subject & AuthProvider & Auth & Session Statuses
type Status enum

const (
	StatusActive              Status = "active"
	StatusInactive            Status = "inactive"
	StatusPendingVerification Status = "pending_verification"
	StatusExpired             Status = "expired"
	StatusBlocked             Status = "blocked"
	StatusRevoked             Status = "revoked"
)

// AuthProviderProtocol AuthProvider Protocol
type AuthProviderProtocol enum

const (
	ProtocolOIDC AuthProviderProtocol = "oidc"
	ProtocolSAML AuthProviderProtocol = "saml"
)

// AuthType Auth Type
type AuthType enum

const (
	AuthTypePassword AuthType = "password"
	AuthTypeTOTP     AuthType = "totp"
	AuthTypeToken    AuthType = "auth_token"
	AuthTypeOIDC     AuthType = "oidc"
	AuthTypeSAML     AuthType = "saml"
)

// PolicyEffect Policy Effect
type PolicyEffect enum

const (
	EffectAllow PolicyEffect = "allow"
	EffectDeny  PolicyEffect = "deny"
)

// AuditChangeType Audit Change Type
type AuditChangeType enum

const (
	ChangeTypeCreate AuditChangeType = "create"
	ChangeTypeUpdate AuditChangeType = "update"
	ChangeTypeDelete AuditChangeType = "delete"
)
