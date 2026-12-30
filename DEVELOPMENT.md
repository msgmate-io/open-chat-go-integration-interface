# Developing Open-Chat integrations

This guide is the reference for building, wiring and shipping an Open-Chat
integration. It describes the stable integration abstraction (`Definition` and
the versioned `Host`), how an integration is compiled into a profile, and the
development workflow shared by the public and private integration repositories.

## What is an integration?

Integrations are separate Go modules compiled into the Open-Chat server through
the integration manager. An integration registers a `Definition` once from its
package `init()` (via `integrationinterface.MustRegister`). The core never
imports an integration by name; it discovers compiled integrations through the
generated side-effect import file for the selected build profile.

The two shared interface modules are:

| Module | Repository | Purpose |
| --- | --- | --- |
| Integration interface | [`open-chat-go-integration-interface`](https://git.msgmate.io/open-chat/open-chat-go-integration-interface) | `Definition`, frontend/API/model/tool/bootstrap contributions and the versioned `Host` capability surface. |
| Tool interface | [`open-chat-go-tool-interface`](https://git.msgmate.io/open-chat/open-chat-go-tool-interface) | Callable tool definitions/models use at runtime. |

Every integration is declared in the host's `integrations.yaml` manifest
(`integrations.<id>` with module/import path, source repository, checkout path
and optional frontend contribution) and selected by one or more profiles.

## Minimal definition

```go
package my_integration

import (
    "context"
    "embed"
    "io/fs"
    "strings"

    "git.msgmate.io/open-chat/open-chat-go-integration-interface/integrationinterface"
)

//go:embed frontend_assets
var assets embed.FS

//go:embed README.md
var readme string

func init() {
    integrationinterface.MustRegister(integrationinterface.Definition{
        Name:           "my_integration",
        AdminOnly:      false,
        UserAccessible: true,
        ReadmeMarkdown: strings.TrimSpace(readme),
        APIRoutes:      []string{"GET /api/v1/integrations/my_integration/items"},
        APIRouteDocs: []integrationinterface.APIRouteDoc{
            {Route: "GET /api/v1/integrations/my_integration/items", Summary: "List items", RequiredAuth: []string{"SessionAuth"}},
        },
        FrontendPages: []integrationinterface.FrontendPage{
            {Route: "/integrations/my_integration", Public: false, AssetPath: "index.html", Description: "Management page"},
        },
        FrontendAssets: mustSubFS(assets, "frontend_assets"),
        RouteRegistrar: func(v1Private, root *http.ServeMux) {
            v1Private.HandleFunc("GET /integrations/my_integration/items", listItems)
        },
        ModelProviders: []func() []interface{}{
            func() []interface{} { return []interface{}{&Item{}} },
        },
        Migrations: []integrationinterface.Migration{
            {Name: "my_integration.schema", Run: migrate},
        },
        ToolDefinitions: []toolinterface.Definition{ /* tools */ },
        RuntimeEnvVars: []integrationinterface.RuntimeEnvVar{
            {Key: "OCI_MY_INTEGRATION_ENABLED", Sensitive: false, Description: "Enable the integration."},
        },
        RuntimeConfigAliases: []integrationinterface.RuntimeConfigAlias{
            {JSONKey: "enabled", EnvKey: "OCI_MY_INTEGRATION_ENABLED"},
        },
        ExtendDefaultConfig: integrationinterface.CrossContextDevelopmentConfig(
            "./clients/integrations/my_integration/DEVELOPMENT.md",
        ),
    })
}
```

`Name` must be unique and lowercase. Tool names are global across all compiled
integrations. Hook/maintenance functions can be exposed through `Functions` and
`CLICommands`; the latter lets an integration contribute top-level commands
such as `open-chat cross-context init`.

## Contributions on `Definition`

- **Routes**: `RouteRegistrar` receives the authenticated `/api/v1` mux (prefix
  stripped) and the public root mux. `ServerExtension` is the newer single
  declaration for models, migrations and routes.
- **Models/migrations**: `ModelProviders` / `Migrations` or
  `ServerExtension.Models` / `ServerExtension.Migrations`. Models are
  auto-migrated; migrations are idempotent and run after model creation. Rows
  embedding `database.Model` are soft-deletable; uniqueness-checked ensure paths
  must upsert/revive tombstones rather than `FirstOrCreate`.
- **Frontend pages/docs**: `FrontendPages`, `FrontendRoutes`, `FrontendDocs`
  plus an embedded `FrontendAssets` filesystem. `FrontendDoc` entries appear in
  integration overview/docs navigation; `Root: true` opts out of the
  `/integrations/<name>` route prefix for first-party routes.
- **Tools**: `ToolDefinitions` using the tool interface; models call these.
- **Bootstrap**: `Bootstrap` receives integration-scoped startup config
  (`bootstrap.<name>` and `integrations.<name>`), while `RuntimeEnvVars` and
  `RuntimeConfigAliases` map the `integrations.<name>.<key>` config block to
  runtime environment variables. `BotBootstrapConfigs` seed default bots.
- **Events**: `AuthEventSink`, `CIFailureEventSink`, `InteractionEventSink`.
- **Defaults**: `SharedConfigDefaults` fills missing bot/chat shared-config keys.
  `ExtendDefaultConfig` contributes defaults to the resolved open-chat server
  configuration document (`bootstrap`, `env`, `integrations`, ...): explicit
  user values win, nested maps merge, and lists are appended with duplicates
  removed so several integrations can extend one list.
- **CLI**: `CLICommands` contributes `open-chat <name>` subcommands; compiled
  out integrations contribute nothing.
- **Docs/context**: every integration repository keeps a `DEVELOPMENT.md` with
  its development-specific context and registers it through
  `integrationinterface.CrossContextDevelopmentConfig("./clients/integrations/<id>/DEVELOPMENT.md")`
  in `ExtendDefaultConfig`. The public `cross_context` integration turns those
  declarations into `./AGENTS.md`, `./CLAUDE.md` and the workspace
  `DEVELOPMENT.md` via `open-chat cross-context init`.

## Host boundary

Integrations must reach core services through the versioned `Host` interface
(`integrationinterface.RequireHost()`) instead of importing `backend/...`.
The core installs its adapter at every boot path. `Host` exposes configuration
reads/writes, logging, request-scoped storage, chat backends, workspace leases,
web tools, token/session minting, users, the generic agent tool loop and
sessions. `HostVersion` is incremented when the capability surface changes.

The host-surface guard keeps `fs.FS`, `http.ServeMux` and `*gorm.DB` out of the
`Host` surface; route/asset registration stays on `Definition`, and storage is
an opaque handle. Ship sibling `replace` directives in the integration's
`go.mod` (`replace git.msgmate.io/open-chat/open-chat-go-integration-interface => ../../go_integration_interface`)
and commit `go.sum`, so the module also builds standalone (`GOWORK=off`) in its
own CI:

```bash
python3 development/scripts/check_integration_decoupling.py --module-dir .
GOWORK=off go build ./... && GOWORK=off go test ./...
```

## Frontend pages owned by an integration

React/Vike pages live in the integration repository under `frontend/pages/`.
An `integration.frontend.json` at the repository root declares mounts and the
prerendered assets:

```json
{
  "name": "my_integration",
  "mounts": [
    {"source": "pages", "dest": "integrations/my_integration"}
  ],
  "pages": [
    {"source": "integrations/my_integration", "asset": "index.html"}
  ]
}
```

- `mounts` symlinks a directory under the integration's `frontend/` into the
  host aggregator's `frontend/pages/<dest>`. The destination determines the
  Vike route, so `{"source": "pages/docs", "dest": "docs"}` mounts a root
  `/docs` route while the default mount lives under `/integrations/<id>`.
- `pages` maps each prerendered route (`source`, relative to `dist/client`) to
  the embedded asset path (`asset`, inside `frontend_assets/`).
- `extension` optionally registers cross-integration chat UI from the page set.

Build/export flow:

1. `openchat-integrations prepare --profile <profile>` syncs checkouts,
   resolves the Go workspace (`backend/go.work`, generated imports/build tags)
   and links integration frontend pages.
2. `npm --prefix frontend run build` (Vike) prerenders every route.
3. `openchat-integrations export --profile <profile> --dist-dir frontend/dist/client`
   copies the HTML into each integration's `frontend_assets/`.
4. The Go definition embeds `frontend_assets` and registers the pages.

The manager prunes stale integration links on profile changes and anchors each
linked integration's `node_modules` to the aggregator so Vite resolves packages
from the host. Inside the dev Compose stack the `integration-sync` service runs
this automatically before frontend/backend start.

## Documentation pages and the docs integration

The public platform documentation is owned by the public
`open-chat-go-docs-integration` repository (`docs` integration, included in
every profile). It owns the `/docs` Vite page, the MDX content, the
documentation React components and the docs API/MCP surface. The core frontend
only keeps the shared `@open-chat-go/ui` components and the generic MDX
pipeline (frontmatter, heading slugs, code highlighting). A custom build may
still drop the docs integration from a bespoke profile without touching core
code; the docs integration also exposes an authenticated MCP endpoint
(`/api/v1/integrations/docs/mcp`) for agents that need searchable docs context.

Integration-specific documentation stays in the integration repository
(`README.md` for user-facing overview; `DEVELOPMENT.md` for developer context;
`FrontendDocs` for served docs pages). Do not add private-integration pages or
runbooks to the public repository.

## Local development workflow

```bash
# from the host open-chat-go checkout
python3 -m venv .venv
.venv/bin/pip install ./development/build-tools

.venv/bin/openchat-integrations list --profile core-only
.venv/bin/openchat-integrations prepare --profile core-only
.venv/bin/openchat-integrations dev --integration my_integration --path ../my-integration-fork
```

- `dev` writes a gitignored `integrations.local.yaml` override; the environment
  variable `OPENCHAT_INTEGRATION_<ID>_PATH` works too.
- `sync --frozen` checks out the commits pinned by `integrations.lock.json` /
  the private lock; run a non-frozen `sync` after pushing an integration change
  and commit the refreshed pins.
- Profile-specific extra repositories and symlinks are declared in
  `profile_setup.yaml`; `setup` materializes them automatically.
- `integration-module-ci.sh` builds one integration module standalone against
  the interface module and runs its tests.
- Context initialization runs automatically during development/build setup
  after integrations are materialized and the first `open-chat` build exists;
  the explicit command is `open-chat cross-context init`.

## Testing checklist

- Unit tests in the integration module: `GOWORK=off go test ./...`.
- Host wiring: `GOWORK=off go build ./...` in the integration checkout.
- Frontend: `npm run build` in `frontend/` plus `openchat-integrations export`
  for changed pages/docs.
- Smoke the affected API routes against the dev stack at
  `http://localhost:1984`; verify `/integrations/<id>` overview and docs links.
- Do not leave generated secrets, checkouts or build artifacts tracked.
