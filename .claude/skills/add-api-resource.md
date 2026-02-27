---
description: Add a new Laravel Cloud API resource (endpoint + model + UI view) to the TUI
user_invocable: true
---

# Add API Resource

When adding a new Laravel Cloud API resource to the TUI, follow this checklist:

## 1. Check the OpenAPI spec
Fetch `https://cloud.laravel.com/api-docs/api.json` to discover the endpoint paths, methods, and attribute schemas for the new resource.

## 2. Create the model (`internal/model/<resource>.go`)
- Define the struct with exported fields matching the API attributes
- Add status constants if the resource has a status field
- Follow existing patterns in `model/environment.go` or `model/deployment.go`

## 3. Create the API file (`internal/api/<resource>.go`)
- Add `List<Resource>`, `Get<Resource>`, and any write methods (Create, Update, Delete)
- Write a `decode<Resource>` function that maps `ResourceObject` → model struct
- Use `DecodeList[T]` / `DecodeOne[T]` from `jsonapi.go` for JSON:API decoding
- Follow the exact patterns in `api/domains.go` (simple) or `api/deployments.go` (with write ops)

## 4. Create the view (`internal/ui/views/<resource>.go`)
- Implement the `ui.View` interface: `Title()`, `Init()`, `Update()`, `View()`, `Hints()`
- Use spinner + async fetch pattern (see `views/domains.go` as template)
- Add a private `*LoadedMsg` type for the fetch result
- Add `rebuildTable()` for table construction with Lip Gloss styles
- For write operations, use `components.Confirm` before mutating

## 5. Wire navigation (`internal/ui/shared/messages.go` + `internal/ui/factory.go`)
- Add a `NavigateTo<Resource>Msg` in `shared/messages.go`
- Add a case in `factory.go` `createViewFromMsg()` to construct the view
- Add key binding in the parent view to navigate to the new resource

## 6. Update CLAUDE.md
- Add the new endpoints to the "Laravel Cloud API Endpoints Used" table
- Remove the resource from the "Not Yet Implemented" section if listed

## 7. Build and verify
```bash
make build && make lint
```
