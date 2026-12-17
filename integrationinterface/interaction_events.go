package integrationinterface

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// InteractionEventKind values describe the lifecycle moment of an interaction
// (a chat that involves an automated participant). The core emits them; an
// integration consumes them through InteractionEventSink.
const (
	// InteractionEventStarted is emitted right after a chat that involves an
	// automated participant has been created (a new interaction), before any
	// assistant turn has finished.
	InteractionEventStarted = "started"
	// InteractionEventFinished is emitted when an assistant turn in the chat
	// has finished, so consumers that need a reply can react without polling.
	InteractionEventFinished = "finished"
)

// InteractionEvent is the secret-free payload the core hands to every
// registered interaction-event sink. It carries the chat identity, the
// participants and (for finished events) the assistant message, so an
// integration can decide on its own whether and how to react (for example the
// internal automations integration starts its chat labelling as soon as an
// interaction starts instead of waiting for the next scheduled scan).
type InteractionEvent struct {
	// DB is the process database handle. Sinks that persist state use it
	// instead of holding global state of their own.
	DB *gorm.DB
	// Kind is one of the InteractionEvent* constants.
	Kind string
	// ChatUUID identifies the interaction chat.
	ChatUUID string
	// ChatType is the chat's chat_type (conversation, interaction:<tool>, ...).
	ChatType string
	// UserIDs lists every participant of the chat.
	UserIDs []uint
	// HumanUserIDs lists the non-automated participants.
	HumanUserIDs []uint
	// AutomatedUserIDs lists the automated (agent/bot) participants.
	AutomatedUserIDs []uint
	// MessageUUID is set for finished events (the assistant message that just
	// finished).
	MessageUUID string
	// OccurredAt is the event timestamp in UTC.
	OccurredAt time.Time
}

// InteractionEventFunc receives interaction lifecycle events. Implementations
// must be safe for concurrent use, must return quickly (the core calls them off
// the request path but serialised per sink) and must never change the chat.
// Errors are logged by the server and otherwise ignored.
type InteractionEventFunc func(ctx context.Context, event InteractionEvent) error
