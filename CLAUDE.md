# Cloud TUI

A k9s-style terminal UI for managing Laravel Cloud resources.

## Tech Stack

- **Go** with **Bubble Tea** (charmbracelet/bubbletea) TUI framework
- **Bubbles** for table, viewport, spinner, text input components
- **Lip Gloss** for terminal styling
- **JSON:API** (`application/vnd.api+json`) protocol for Laravel Cloud API

## Build & Run

```bash
export LARAVEL_CLOUD_API_TOKEN=your-token
make build   # builds ./cloud-tui binary
make run     # go run .
make test    # go test ./...
make lint    # go vet ./...
```

Optional: `LARAVEL_CLOUD_BASE_URL` overrides the default base URL (`https://cloud.laravel.com/api`).

## Project Structure

```
internal/
  api/           # HTTP client, JSON:API decoding, per-resource endpoints
  model/         # Domain structs (Application, Environment, Deployment, etc.)
  ui/
    app.go       # Root Bubble Tea model, view stack navigation, global keys
    factory.go   # View constructors (breaks circular import)
    keys.go      # Global key bindings (q=back, ctrl+c=quit, R=refresh)
    shared/      # Message types shared between ui and views packages
    views/       # One file per resource view (table + fetch logic)
    components/  # Reusable UI: header, statusbar, confirm dialog, toast
```

## Architecture Patterns

- **View Stack**: Navigation uses push/pop. Enter drills down, q/Esc goes back. Breadcrumb trail in header.
- **Header Permanence**: Header + status bar are rendered by `app.go`, not individual views. `bodyHeight()` dynamically calculates available view area minus chrome (header + statusbar + spacing). Views receive reduced height via `WindowSizeMsg`.
- **Dashboard**: `ApplicationsView` is the root dashboard — fetches apps, databases, caches, and buckets together. Shows apps table + 3 resource summary cards with rounded borders.
- **Async Data**: All API calls run via `tea.Cmd`. Spinner shown while loading. Views never block.
- **Generic JSON:API**: `DecodeList[T]` and `DecodeOne[T]` in `jsonapi.go` handle the envelope. Each resource file provides a `decode*` function mapping attributes to model structs.
- **Import Cycle Fix**: `internal/ui/shared` holds message types. Both `ui` and `views` import from `shared`, never from each other.

## Conventions

- Views implement the `ui.View` interface: `Title()`, `Init()`, `Update()`, `View()`, `Hints()`.
- Table views follow the pattern: spinner on load, fetch via `tea.Cmd`, `rebuildTable()` on data arrival or resize.
- **Empty cell handling**: Always use `dash()` helper for table cell values that might be empty strings. Empty cells cause bubbles table column alignment to break.
- Confirm dialogs for destructive actions (start/stop env, trigger deploy, delete resource).
- Text input mode for creation flows (commands, environment variables).
- Status colors: green=running/succeeded/active/available, purple=deploying/building, yellow=pending/provisioning, red=failed, gray=stopped/hibernating/cancelled/deleting.
- Status dots use `*` character (not Unicode bullet `●`) for terminal compatibility.
- **ASCII art**: Render multi-line ASCII art line-by-line with individual lipgloss styling. Never use `lipgloss.PlaceHorizontal` on multi-line styled strings — ANSI codes break width calculation.

## Resources Implemented

### Applications (Dashboard)
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/applications` | `ListApplications` | `api/applications.go` |
| GET | `/applications/{id}` | `GetApplication` | `api/applications.go` |

### Environments
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/applications/{appID}/environments` | `ListEnvironments` | `api/environments.go` |
| GET | `/environments/{id}` | `GetEnvironment` | `api/environments.go` |
| POST | `/environments/{id}/start` | `StartEnvironment` | `api/environments.go` |
| POST | `/environments/{id}/stop` | `StopEnvironment` | `api/environments.go` |
| GET | `/environments/{id}/logs` | `GetEnvironmentLogs` | `api/environments.go` |

### Deployments
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/environments/{envID}/deployments` | `ListDeployments` | `api/deployments.go` |
| GET | `/deployments/{id}` | `GetDeployment` | `api/deployments.go` |
| POST | `/environments/{envID}/deployments` | `CreateDeployment` | `api/deployments.go` |
| GET | `/deployments/{id}/logs` | `GetDeploymentLogs` | `api/deployments.go` |

### Domains
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/environments/{envID}/domains` | `ListDomains` | `api/domains.go` |
| GET | `/domains/{id}` | `GetDomain` | `api/domains.go` |

### Commands
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/environments/{envID}/commands` | `ListCommands` | `api/commands.go` |
| POST | `/environments/{envID}/commands` | `CreateCommand` | `api/commands.go` |

### Environment Variables
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/environments/{envID}/environment-variables` | `ListEnvironmentVariables` | `api/variables.go` |
| POST | `/environments/{envID}/environment-variables` | `CreateEnvironmentVariable` | `api/variables.go` |
| PATCH | `/environment-variables/{id}` | `UpdateEnvironmentVariable` | `api/variables.go` |
| DELETE | `/environment-variables/{id}` | `DeleteEnvironmentVariable` | `api/variables.go` |

### Database Clusters
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/database-clusters` | `ListDatabaseClusters` | `api/databases.go` |
| GET | `/database-clusters/{id}` | `GetDatabaseCluster` | `api/databases.go` |
| DELETE | `/database-clusters/{id}` | `DeleteDatabaseCluster` | `api/databases.go` |

### Caches
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/caches` | `ListCaches` | `api/caches.go` |
| GET | `/caches/{id}` | `GetCache` | `api/caches.go` |
| DELETE | `/caches/{id}` | `DeleteCache` | `api/caches.go` |

### Object Storage Buckets
| Method | Path | Function | File |
|--------|------|----------|------|
| GET | `/filesystem-buckets` | `ListBuckets` | `api/buckets.go` |
| GET | `/filesystem-buckets/{id}` | `GetBucket` | `api/buckets.go` |
| DELETE | `/filesystem-buckets/{id}` | `DeleteBucket` | `api/buckets.go` |
| GET | `/filesystem-buckets/{id}/keys` | `ListBucketKeys` | `api/buckets.go` |
| POST | `/filesystem-buckets/{id}/keys` | `CreateBucketKey` | `api/buckets.go` |

### Not Yet Implemented (check OpenAPI spec for new endpoints)
- Worker/scheduler management
- Network rules
- Notifications/webhooks
