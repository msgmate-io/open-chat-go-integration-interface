package integrationinterface

import (
	"context"
	"io/fs"
	"net/http"

	"github.com/msgmate-io/go-tool-interface/toolinterface"
	"github.com/urfave/cli/v3"
	"gorm.io/gorm"
)

type Function func(ctx context.Context, payload map[string]interface{}) (interface{}, error)

// CLICommand declares an extra top-level `open-chat <Name>` subcommand that an
// integration contributes to the Open-Chat CLI. Integrations keep their own
// command implementations inside their repository; the core only wires the
// returned commands into the root command when the integration is compiled in.
type CLICommand struct {
	// Name is the command name shown in `open-chat --help`.
	Name string
	// Command builds the urfave/cli command. It is invoked lazily so an
	// integration only pays for constructing commands it exposes.
	Command func() *cli.Command
}

type FrontendRoute struct {
	Route       string
	Public      bool
	Description string
	Handler     http.HandlerFunc
	// Root mounts a first-party route outside the default
	// /integrations/<name> prefix (e.g. /sign-up). Only trusted,
	// first-party integrations should use it.
	Root bool
}

type FrontendPage struct {
	Route       string
	Public      bool
	Description string
	AssetPath   string
	// Root mounts a first-party page outside the default
	// /integrations/<name> prefix (e.g. /sign-up). Only trusted,
	// first-party integrations should use it.
	Root bool
}

// FrontendDoc declares an integration-owned documentation page. The frontend
// implementation lives in the integration checkout exactly like a
// FrontendPage (a prerendered Vike route served under /integrations/<name>/…);
// the extra metadata lets the core frontend render documentation navigation,
// group pages into sections and surface them from the /integrations overview.
type FrontendDoc struct {
	Route       string
	Title       string
	Description string
	AssetPath   string
	Public      bool
	// Root mounts a first-party documentation route outside the default
	// /integrations/<name> prefix. Only trusted, first-party integrations
	// should use it.
	Root bool
	// Section groups documentation pages in the docs navigation.
	Section string
	// Order sorts documentation pages within their section.
	Order int
}

type APIRouteParameter struct {
	Name        string
	In          string
	Type        string
	Required    bool
	Description string
}

type APIRouteDoc struct {
	Route        string
	Summary      string
	Description  string
	RequiredAuth []string
	Parameters   []APIRouteParameter
}

type RuntimeEnvVar struct {
	Key         string
	Sensitive   bool
	Description string
	// Label is the human readable field label. Falls back to a humanized Key
	// when empty.
	Label string
	// Type hints the settings UI renderer. One of
	// "string"|"bool"|"number"|"select"|"json"|"secret". When empty the type is
	// inferred from Sensitive/Key/value.
	Type string
	// Group is the form section the field belongs to.
	Group string
	// Order sorts fields within their group.
	Order int
	// Default is the default value suggested for the field.
	Default string
	// Placeholder is shown inside empty inputs.
	Placeholder string
	// Options restricts the allowed values when Type is "select".
	Options []string
	// Required marks the field as mandatory in the settings UI.
	Required bool
	// Advanced collapses the field under an "Advanced" section.
	Advanced bool
	// Min is the inclusive lower bound for numeric fields.
	Min *float64
	// Max is the inclusive upper bound for numeric fields.
	Max *float64
	// Step is the input step granularity for numeric fields.
	Step *float64
	// UserVisible marks a field whose resolved value is safe and relevant to
	// show to non-admin users (for example in integration frontend pages).
	UserVisible bool
}

type RuntimeConfigAlias struct {
	JSONKey     string
	EnvKey      string
	Description string
}

type Migration struct {
	Name string
	Run  func(db *gorm.DB) error
}

type BotIdentityConfig struct {
	Username    string `json:"username"`
	Email       string `json:"email,omitempty"`
	Password    string `json:"password"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	IsPublic    *bool  `json:"is_public,omitempty"`
	IsActive    *bool  `json:"is_active,omitempty"`
}

type BotBootstrapConfig struct {
	PrimaryOwner            string                 `json:"primary_owner"`
	AdditionalOwners        []string               `json:"additional_owners,omitempty"`
	Bot                     BotIdentityConfig      `json:"bot"`
	DefaultSharedConfig     map[string]interface{} `json:"default_shared_config"`
	AllowedModelBackends    []string               `json:"allowed_model_backends,omitempty"`
	InheritDefaultBotModels bool                   `json:"inherit_default_bot_models,omitempty"`
	OverwriteIfExists       bool                   `json:"overwrite_if_exists,omitempty"`
}

// BootstrapSources carries server startup inputs to an integration's optional
// Bootstrap hook. It exposes raw, integration-scoped data so each integration
// owns its own decoding instead of the core server hardcoding per-integration
// bootstrap wiring.
type BootstrapSources struct {
	// DB is the initialized database handle.
	DB *gorm.DB
	// AdminUsername is the bootstrap admin user the integration should grant
	// ownership to by default.
	AdminUsername string
	// Config is the `bootstrap.<name>` section of the resolved open-chat
	// config for this integration, if present.
	Config map[string]interface{}
	// Integrations is the full `integrations.<name>` config section, useful for
	// runtime env aliases declared by the integration.
	Integrations map[string]map[string]interface{}
	// Env looks up an environment variable (OCI_* runtime config overrides).
	Env func(key string) (string, bool)
}

// BootstrapFunc is invoked once at server startup after the database and admin
// user are ready. Returning an error aborts startup.
type BootstrapFunc func(ctx context.Context, sources BootstrapSources) error

type Definition struct {
	Name           string
	AdminOnly      bool
	UserAccessible bool
	ReadmeMarkdown string
	APIRoutes      []string
	APIRouteDocs   []APIRouteDoc
	FrontendRoutes []FrontendRoute
	FrontendPages  []FrontendPage
	FrontendDocs   []FrontendDoc
	FrontendAssets fs.FS
	// Labels are free-form labels used to filter integrations in the
	// /integrations overview (e.g. "core", "full"). The build tooling also
	// derives "core"/"full" from the selected integration profile and merges
	// them with these.
	Labels               []string
	ModelProviders       []func() []interface{}
	RouteRegistrar       func(v1Private *http.ServeMux, root *http.ServeMux)
	Functions            map[string]Function
	SharedConfigDefaults func(current map[string]interface{}) map[string]interface{}
	ToolDefinitions      []toolinterface.Definition
	RuntimeEnvVars       []RuntimeEnvVar
	RuntimeConfigAliases []RuntimeConfigAlias
	Migrations           []Migration
	BotBootstrapConfigs  []BotBootstrapConfig
	Bootstrap            BootstrapFunc
	// AuthEventSink, when set, receives authentication events emitted by the
	// core server (login attempts, success and failure). It lets integrations
	// own richer login-history and audit trails without the core hardcoding
	// per-integration persistence.
	AuthEventSink AuthEventFunc
	// EventSinks, when set, maps a generic integration event kind (for
	// example "ci_failure") to the sink that handles it. The core fans an
	// incoming IntegrationEvent out to the sink registered for its Kind; a
	// kind with no registered sink is reported as handled=false with a nil
	// error, so integrations that do not implement a kind are unaffected.
	// Sinks must be concurrency-safe and must not block the emitting caller.
	EventSinks map[string]EventSinkFunc
	// CLICommands declares extra `open-chat` subcommands contributed by this
	// integration. Compiled-out integrations contribute nothing, so CLI
	// extensions always mirror the integration profile of the build.
	CLICommands []CLICommand

	// AgentConfig reports whether a shared config declares an agent owned by
	// this integration (eg a native coder agent). When set, the core consults it
	// instead of any built-in agent detection.
	AgentConfig func(config map[string]interface{}) bool
	// AgentDefaults merges the integration's bot-level defaults into a bot's
	// shared config (the config a bot's default shared config is built from).
	AgentDefaults func(config map[string]interface{}) map[string]interface{}
	// AgentInteractionDefaults merges the integration's interaction-time
	// defaults into an interaction's effective shared config at create/dispatch
	// time. tools/tags are the interaction's resolved tool names and tags;
	// toolInit/overrides are the caller's tool-init and config overrides.
	AgentInteractionDefaults func(config map[string]interface{}, tools, tags []string, toolInit, overrides map[string]interface{}) map[string]interface{}
	// AgentChatSetup applies the integration's chat-create-time defaults (eg the
	// coder dev set-up) to a chat's resolved shared config.
	AgentChatSetup func(config map[string]interface{}, tags []string, toolInit map[string]interface{}) map[string]interface{}
	// AgentInteractionTags returns the tags an integration's interaction should
	// carry on top of the caller's explicit ones.
	AgentInteractionTags func(config map[string]interface{}, botName string, explicit []string) []string
}
