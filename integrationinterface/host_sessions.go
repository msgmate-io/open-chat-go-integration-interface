package integrationinterface

import (
	"time"

	"gorm.io/gorm"
)

// DefaultSessionTTL bounds a minted session when the caller passes a
// non-positive ttl. A minted session is short-lived by design: it exists to
// authenticate a bounded piece of integration work (one controller pass, one
// dispatch), not to stand in for a long-lived API token.
const DefaultSessionTTL = 15 * time.Minute

// Sessions mints and revokes short-lived, user-scoped session credentials for
// integrations that act outside an HTTP request: a scheduled controller, a
// background worker or a bootstrap hook has no request cookie, and the Host
// deliberately does not expose the core's session table.
//
// The minted value is the raw session token. The caller sends it exactly like
// a browser session (`Cookie: session_id=<token>`), so every existing
// authenticated API route works without a new credential audience. The session
// carries the user's full privileges, so an integration must only mint it for
// the owner it is already configured to act as, must keep the ttl short and
// must revoke it when the work is done.
//
// The interface module keeps the ORM dependency minimal: db is the concrete
// storage handle the integration already holds (Storage.Handle()).
type Sessions interface {
	// MintSession creates a session for userID that expires after ttl
	// (DefaultSessionTTL when ttl <= 0) and returns its raw token.
	MintSession(db *gorm.DB, userID uint, ttl time.Duration) (string, error)
	// RevokeSession deletes the session identified by the raw token. Revoking
	// an unknown or already-revoked token is a no-op.
	RevokeSession(db *gorm.DB, token string) error
}
