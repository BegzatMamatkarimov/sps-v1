---
name: sps-endpoint
description: Step-by-step recipe for adding or changing a Go API endpoint in SPS (query, service, handler, RBAC rows, tests). Use whenever a task adds or changes an endpoint.
---
# Add an endpoint

1. Contract: find the row in `docs/api.md` (Grep the path). Request, response, roles, errors come only from there.
2. SQL: add queries to `backend/queries/<feature>.sql` with sqlc annotations (`-- name: X :one|:many|:exec`). Bulk loads use `= ANY($1::uuid[])`, never a query per row. `make gen`.
3. Domain: math goes to `internal/domain` as a pure function with a table test first.
4. Service: `internal/service/<feature>.go`, method `(ctx, actor auth.Actor, input) (out, error)`. Check ownership here; foreign resource → `httpx.ErrNotFound`. Wrap DB errors with context.
5. Handler: `internal/handler/<feature>.go`: decode → validate (`validate` tags; field codes `required|invalid|too_long|out_of_range`) → service → `httpx.Respond`. Register in `RegisterX` with the right `RequireRole` group.
6. RBAC: add rows to `internal/handler/rbac_<feature>_test.go` for 4 roles + anonymous.
7. API tests in `internal/handler/<feature>_test.go`: happy path, 422 with `fields`, foreign → 404, plus any 409 rule.
8. Frontend contract: add the types to `frontend/src/api/<feature>.types.ts` (camelCase, enums from `common.ts`).
9. `make check`.
