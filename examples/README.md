# Usage examples

The examples below are integration snippets, not standalone programs. Apply the real package migrations first and provide a caller-owned primary PostgreSQL pool and authenticated user identity. See the root README for registration and full API usage. Do not use client-provided IDs as identity or expose management functions without authorizing the administrator.

## 1. Provision a role and permission

```go
import permission "github.com/Vitorpignataro/laravel-go-permission"

// ctx and primaryDB (*sql.DB) are provided by the application.
manager, err := permission.NewManager(primaryDB)
if err != nil { return err }

// Provision once in a trusted administrative path; these create calls
// return a conflict if the name already exists.
role, err := manager.CreateRole(ctx, "invoice-operator")
if err != nil { return err }
perm, err := manager.CreatePermission(ctx, "invoices.update")
if err != nil { return err }
if err := manager.GrantPermissionToRole(ctx, role.ID, perm.ID); err != nil { return err }
if err := manager.AssignRole(ctx, "42", role.Name); err != nil { return err }
```

These calls are individually atomic where documented, not one atomic provisioning operation. Use a caller-owned READ COMMITTED transaction and `NewManagerWithTx` when the entire sequence must commit together. The application owns the pool and transaction lifecycle.

## 2. Protect a native Laravel Go route

```go
import (
    guardlaravel "github.com/Vitorpignataro/laravel-go-permission/middleware/laravel"
    "go.laravel.com/web"
)

// Within the application's registered web routes, with its typed auth middleware:
guard := guardlaravel.NewFromContext()
route.Get("/invoices/update-check", func(r *web.Request) *web.Response {
    return web.JSON(map[string]any{"authorized": true})
}).Middleware(guard.Require("invoices.update"))
```

A guest receives 401; an authenticated user missing the grant receives 403; operational failures deny access. This global check does not authorize an individual invoice.

## 3. Apply a resource policy

```go
import (
    "context"
    "github.com/Vitorpignataro/laravel-go-permission/authz"
    "github.com/Vitorpignataro/laravel-go-permission/policy"
)

// invoice is loaded from trusted storage, authenticatedID is canonical.
decision, err := policy.Evaluate(ctx, manager.Can, authz.Request{
    SubjectID: authenticatedID,
    Action: "invoices.update",
    Resource: &authz.Resource{Type: "invoice", ID: invoice.ID},
}, func(_ context.Context, req authz.Request) (bool, error) {
    return invoice.OwnerID == req.SubjectID && invoice.Status == "pending", nil
})
if err != nil { return err }
if !decision.Allowed { return authz.ErrForbidden }
// Perform the protected operation with appropriate transaction/conditional-write checks.
```

The global permission and resource condition must both allow the action. Revalidate mutable resource attributes during real writes. The library does not enforce tenancy or revoke decisions already returned to the caller.
