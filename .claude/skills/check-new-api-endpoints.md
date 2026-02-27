---
description: Check the Laravel Cloud API for new endpoints not yet implemented in the TUI
user_invocable: true
---

# Check for New API Endpoints

## Steps

1. Fetch the OpenAPI spec:
   ```
   https://cloud.laravel.com/api-docs/api.json
   ```

2. Extract all endpoint paths from the spec.

3. Compare against the currently implemented endpoints listed in CLAUDE.md under "Laravel Cloud API Endpoints Used".

4. Report any new endpoints found, grouped by resource type.

5. For each new endpoint, suggest whether it warrants a new view or can be added to an existing one.

## Currently Implemented Endpoints
- Applications: list, get
- Environments: list, get, start, stop, logs
- Deployments: list, get, create, logs
- Domains: list, get
- Commands: list, create

## Known Missing (from initial review)
- Environment variables CRUD
- Database management
- Worker/scheduler management
- Network rules
- Notifications/webhooks
