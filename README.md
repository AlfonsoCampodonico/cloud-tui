# Cloud TUI

A terminal UI for managing [Laravel Cloud](https://cloud.laravel.com) resources.

```
 _                           _    ____ _                 _
| |    __ _ _ __ __ ___   _____| |  / ___| | ___  _   _  __| |
| |   / _' | '__/ _' \ \ / / _ \ | | |   | |/ _ \| | | |/ _' |
| |__| (_| | | | (_| |\ V /  __/ | | |___| | (_) | |_| | (_| |
|_____\__,_|_|  \__,_| \_/ \___|_|  \____|_|\___/ \__,_|\__,_|
```

Navigate your applications, environments, deployments, databases, caches, and storage buckets — all from the terminal.

## Features

- **Dashboard view** — Applications table with resource summary cards (databases, caches, storage)
- **Drill-down navigation** — Push/pop view stack with breadcrumb trail, just like k9s
- **Environment management** — Start, stop, view logs, and manage environment variables
- **Deployments** — List deployments, trigger new ones, and stream deploy logs
- **Commands** — Run artisan and custom commands against environments
- **Domains** — View domains and SSL status per environment
- **Infrastructure** — Manage database clusters, caches, and object storage buckets with keys
- **Vim-style keybindings** — `j`/`k` navigation, `/` to filter, `enter` to select

## Requirements

- Go 1.25+
- A [Laravel Cloud](https://cloud.laravel.com) API token

## Installation

### From source

```bash
git clone https://github.com/alfonsocampodonico/cloud-tui.git
cd cloud-tui
make build
```

This produces a `./cloud-tui` binary.

### Go install

```bash
go install github.com/alfonsocampodonico/cloud-tui@latest
```

## Usage

```bash
# Required: set your API token
export LARAVEL_CLOUD_API_TOKEN=your-token

# Run it
./cloud-tui
```

Generate a token at **[cloud.laravel.com](https://cloud.laravel.com) > Settings > API Tokens**.

### Environment variables

| Variable | Description | Default |
|----------|-------------|---------|
| `LARAVEL_CLOUD_API_TOKEN` | **(required)** Your Laravel Cloud API token | — |
| `LARAVEL_CLOUD_BASE_URL` | Override the API base URL | `https://cloud.laravel.com/api` |

## Keybindings

### Global

| Key | Action |
|-----|--------|
| `enter` | Select / drill down |
| `q` / `esc` | Go back |
| `ctrl+c` | Quit |
| `R` | Refresh current view |
| `/` | Filter table |
| `j` / `k` | Navigate up/down |
| `?` | Help |

### Resource-specific

| Key | Context | Action |
|-----|---------|--------|
| `s` | Environments | Start environment |
| `S` | Environments | Stop environment |
| `l` | Environments / Deployments | View logs |
| `d` | Environments | Deployments |
| `D` | Environments | Domains |
| `v` | Environments | Environment variables |
| `c` | Environments | Commands |
| `n` | Commands / Variables / Bucket keys | Create new |
| `x` | Databases / Caches / Buckets / Variables | Delete |
| `e` | Variables | Edit variable |
| `t` | Deployments | Trigger new deployment |
## Development

```bash
make build    # Build binary
make run      # Run with go run
make test     # Run tests
make lint     # Run go vet
make clean    # Remove binary
make install  # go install
```

## License

[MIT](LICENSE)
