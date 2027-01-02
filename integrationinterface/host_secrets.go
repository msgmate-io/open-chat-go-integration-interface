package integrationinterface

import "context"

// This file extends the stable Host surface with the core's shared at-rest
// secret sealing capability (HostVersion 7). Integrations persist small
// credentials (Slack workspace tokens, bridge passwords, ...) next to the
// resource they belong to. They hand the plaintext to the Host and keep only
// the opaque SecretEnvelope, so the core owns the provider selection
// (tvault / local-master), key derivation and algorithm metadata instead of
// every integration carrying its own bespoke encryption-key setting.

// SecretEnvelope is the opaque, self-describing sealed-secret envelope produced
// by the core's secretstore provider. Integrations persist it (JSON-encoded)
// next to the resource it belongs to and pass it back to Unseal; they never
// inspect Algorithm/Data.
type SecretEnvelope struct {
	Ref       string `json:"ref,omitempty"`
	OwnerUUID string `json:"owner,omitempty"`
	Scope     string `json:"scope,omitempty"`
	Label     string `json:"label,omitempty"`
	Location  string `json:"location,omitempty"`
	KeyRef    string `json:"key_ref,omitempty"`
	Algorithm string `json:"algorithm,omitempty"`
	Data      []byte `json:"data,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

// SecretSealRequest describes a value to seal. OwnerUUID is normally empty for
// server-global integration credentials (sealed under the boot/provider key);
// Scope groups envelopes (for example "integration:slack").
type SecretSealRequest struct {
	OwnerUUID string
	Scope     string
	Label     string
	Location  string
	KeyRef    string
	Algorithm string
	Plaintext []byte
}

// Secrets exposes the core's secretstore seal/unseal surface and deferred
// config-secret resolution to integrations.
type Secrets interface {
	// ProviderName returns the active secret provider ("tvault" or
	// "local-master"), or "" when no provider is usable.
	ProviderName() string
	// Seal encrypts req.Plaintext with the active provider and returns the
	// opaque envelope. It fails closed with an error when no provider is
	// configured/authorized; callers must never fall back to plaintext.
	Seal(ctx context.Context, req SecretSealRequest) (SecretEnvelope, error)
	// Unseal decrypts an envelope produced by Seal (or a compatible sealed
	// config block).
	Unseal(ctx context.Context, envelope SecretEnvelope) ([]byte, error)
	// ResolveConfigValue resolves a deferred tvault://<ref> reference against
	// the loaded config document's `secrets:` blocks. Plain values pass through
	// unchanged.
	ResolveConfigValue(ctx context.Context, value string) (string, error)
}
