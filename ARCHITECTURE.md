# Application Architecture (Go)

This project uses a **ports-and-adapters (hexagonal)** architecture designed as a **library-first codebase** where consumer usability drives API design. **Services** expose clean, testable APIs; **ports** (Go interfaces) enable dependency injection and testing without infrastructure; **adapters** provide concrete implementations. This architecture prioritizes **explicit boundaries** and **minimal code** over patterns for their own sake—handlers (commands/queries) are introduced only when complexity justifies the abstraction, keeping the codebase maintainable and focused.

---

## Dependency Direction

```
application/services  -->  ports (interfaces)  -->  infrastructure/adapters (impls)
             |                                         ^
             └--(optionally)--> application/handlers ---┘
domain (entities, value objects, domain services) has no deps on infrastructure.
```

---

## Repository Layout (example)

```
.
├─ cmd/
│  └─ api/                  # main package(s)
├─ internal/
│  ├─ application/
│  │  ├─ services/
│  │  │  └─ usersvc.go
│  │  └─ handlers/
│  │     └─ register_user.go
│  ├─ domain/
│  │  └─ user/
│  │     ├─ entity.go
│  │     └─ events.go
│  ├─ ports/
│  │  └─ userrepo.go        # interfaces
│  └─ infrastructure/
│     ├─ db/
│     │  └─ userrepo_sql.go # adapters
│     └─ notify/
│        └─ notifier_sns.go
└─ pkg/                     # (optional) shared helpers, errors, middleware
```

---

## Small vs. Large Use Cases

| Scale | Pattern | Notes |
|---|---|---|
| **Small/simple** | **Service method** | Keep < ~50 LOC; orchestrate domain + ports directly. |
| **Larger/complex** | **Handler** | Define `Command`/`Query` structs + `Handle(ctx, cmd)`; add middleware (validation/authZ/tx/retries/metrics). |

---

## Small Service Method (Go)

```go
package services

import (
	"context"
	"errors"

	"example.com/app/internal/domain/user"
	"example.com/app/internal/ports"
)

type UserService struct {
	Users   ports.UserRepository
	Notify  ports.Notifier
}

func (s *UserService) RegisterUser(ctx context.Context, email, name string) (user.ID, error) {
	if email == "" { return user.ID{}, errors.New("email required") }

	u := user.New(email, name)
	if err := s.Users.Save(ctx, u); err != nil { return user.ID{}, err }
	if err := s.Notify.SendWelcome(ctx, u.Email()); err != nil { return user.ID{}, err }
	return u.ID(), nil
}
```

---

## Handler Pattern (Go)

**Ports**:

```go
package ports

import (
	"context"
	"example.com/app/internal/domain/user"
)

type UserRepository interface {
	Save(ctx context.Context, u *user.User) error
	Get(ctx context.Context, id user.ID) (*user.User, error)
}

type Notifier interface {
	SendWelcome(ctx context.Context, email string) error
}
```

**Command + Handler**:

```go
package handlers

import (
	"context"
	"example.com/app/internal/domain/user"
	"example.com/app/internal/ports"
)

type RegisterUserCommand struct {
	Email string
	Name  string
}

type RegisterUserHandler struct {
	Users  ports.UserRepository
	Notify ports.Notifier
}

func (h *RegisterUserHandler) Handle(ctx context.Context, cmd RegisterUserCommand) (user.ID, error) {
	u := user.New(cmd.Email, cmd.Name)
	if err := h.Users.Save(ctx, u); err != nil { return user.ID{}, err }
	if err := h.Notify.SendWelcome(ctx, u.Email()); err != nil { return user.ID{}, err }
	return u.ID(), nil
}
```

**Service calling a Handler**:

```go
func (s *UserService) RegisterUserWithHandler(ctx context.Context, email, name string) (user.ID, error) {
	h := handlers.RegisterUserHandler{Users: s.Users, Notify: s.Notify}
	return h.Handle(ctx, handlers.RegisterUserCommand{Email: email, Name: name})
}
```

---

## Middleware (Decorator) for Handlers

```go
type HandlerFunc[C any, R any] func(ctx context.Context, cmd C) (R, error)

func WithValidation[C any, R any](next HandlerFunc[C, R], validate func(C) error) HandlerFunc[C, R] {
	return func(ctx context.Context, cmd C) (R, error) {
		if err := validate(cmd); err != nil { var zero R; return zero, err }
		return next(ctx, cmd)
	}
}
```

You can chain transactions, idempotency, retries/circuit breakers, and metrics similarly.

---

## Rule of Thumb

- Start with service methods per use case.
- Promote to handlers when you need consistent middleware, span multiple ports/aggregates, or the method grows past "small".