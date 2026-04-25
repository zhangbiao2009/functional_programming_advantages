# Functional Programming vs Imperative/OOP Programming: A Practical Guide

> **TL;DR**: Use OOP to organize modules, define boundaries, and build the overall architecture. Use FP techniques for complex business logic, long workflows, and high-risk code paths to ensure correctness and testability. They are complementary, not competing.

---

## Table of Contents

1. [The Core Difference](#1-the-core-difference)
2. [Key FP Concepts That Pay Off in Practice](#2-key-fp-concepts-that-pay-off-in-practice)
3. [When to Use FP Techniques](#3-when-to-use-fp-techniques)
4. [When to Stick with OOP / Imperative Style](#4-when-to-stick-with-oop--imperative-style)
5. [When FP Makes Things Worse](#5-when-fp-makes-things-worse)
6. [Practical Patterns](#6-practical-patterns)
7. [Pipeline / Stream Processing](#7-pipeline--stream-processing)
8. [The Hybrid Approach: OOP Skeleton + FP Core](#8-the-hybrid-approach-oop-skeleton--fp-core)
9. [End-to-End Refactoring Example](#9-end-to-end-refactoring-example)
10. [Evolutionary Design: When to Introduce FP Techniques](#10-evolutionary-design-when-to-introduce-fp-techniques)
11. [Quick Decision Reference](#11-quick-decision-reference)

---

## 1. The Core Difference

| Aspect | OOP / Imperative | Functional Programming |
|---|---|---|
| **Focus** | *Nouns* — "Who does this?" | *Verbs* — "How does this evolve?" |
| **Data & Behavior** | Bundled together in objects | Separated — data is inert, functions transform it |
| **State** | Mutable, shared | Immutable, isolated |
| **Strength** | Organizing large systems, defining boundaries | Handling complex logic, ensuring correctness |
| **Mental Model** | Simulating real-world entities | Describing data transformations (like algebra) |

### OOP Strengths
- **System organization**: Clear module boundaries, responsibilities, and navigation (e.g., `OrderService`, `PaymentGateway`).
- **Lifecycle management**: Long-lived stateful objects like connection pools, caches, and servers.
- **Polymorphism via interfaces**: Swapping implementations (e.g., `Storage` interface for S3 vs local disk).
- **UI / component hierarchies**: Modeling component trees in frontend frameworks.

### FP Strengths
- **Correctness**: Pure functions are deterministic — same input always produces same output.
- **Testability**: No need to mock databases or networks to test core logic.
- **Concurrency safety**: Immutable data eliminates race conditions and the need for locks.
- **Composability**: Small functions combine like UNIX pipes or LEGO bricks.

---

## 2. Key FP Concepts That Pay Off in Practice

### 2.1 Pure Functions

A function that depends only on its inputs and produces no side effects.

```go
// Pure — easy to test, easy to reason about
func DeductBalance(user User, amount float64) (User, error) {
    if user.Balance < amount {
        return User{}, errors.New("insufficient funds")
    }
    user.Balance -= amount
    return user, nil
}
```

**Why it matters**: You can write 1,000 unit tests for this function, they run in milliseconds, and they never fail due to network timeouts.

> **Go caveat — value vs pointer semantics**: The example above is only pure because `User` is passed **by value** (struct copy). The line `user.Balance -= amount` modifies the local copy, not the caller's data. If someone later refactors to a pointer receiver (`*User`), this function silently becomes impure — it mutates the caller's data. **Rule**: when writing pure functions in Go, always accept and return structs by value, not by pointer.

### 2.2 Immutability

Instead of modifying existing data, return new copies with changes applied.

**Mutable approach** — race condition waiting to happen:
```go
type Counter struct {
    Counts map[string]int
}

// Two goroutines calling this concurrently = data race + potential crash
func (c *Counter) Increment(key string) {
    c.Counts[key]++
}
```

**Immutable approach** — safe by construction:
```go
// Returns a new map; the original is never touched
func Increment(counts map[string]int, key string) map[string]int {
    result := make(map[string]int, len(counts)+1)
    for k, v := range counts {
        result[k] = v
    }
    result[key]++
    return result
}
```

**Why it matters**: In concurrent programs (Go goroutines, threads), mutable shared state is the #1 source of race conditions. Immutable data is inherently thread-safe — no locks, no mutexes, no `-race` detector surprises.

> **Practical trade-off**: Copying data on every change costs memory and CPU. Use immutability for **shared** data and **core business logic**. For hot loops processing millions of items in a single goroutine, in-place mutation is fine — just keep it contained.

### 2.3 Making Illegal States Unrepresentable

Use the type system to ensure that invalid data combinations **cannot exist** at compile time.

**Traditional approach** — runtime checks:
```go
type Order struct {
    Status       int    // 1: Pending, 2: Shipped, 3: Cancelled
    TrackingID   string // only valid when Shipped
    CancelReason string // only valid when Cancelled
}

// Bug waiting to happen: nothing stops you from reading TrackingID when Status == 3
```

**FP approach** — compile-time guarantees:
```go
type OrderStatus interface{ isStatus() }

type Pending   struct{}
type Shipped   struct{ TrackingID string }
type Cancelled struct{ Reason string }

func (Pending) isStatus()   {}
func (Shipped) isStatus()   {}
func (Cancelled) isStatus() {}

func HandleOrder(status OrderStatus) {
    switch s := status.(type) {
    case Pending:   fmt.Println("Preparing...")
    case Shipped:   fmt.Printf("Shipped, tracking: %s\n", s.TrackingID)
    case Cancelled: fmt.Printf("Cancelled: %s\n", s.Reason)
    }
}
```

When the status is `Shipped`, `Reason` simply doesn't exist. You can't misuse it because it's not there.

> **Go limitation — no exhaustive switch**: Unlike Rust's `match` or Scala's sealed traits, Go does **not** warn you if a `switch` statement is missing a case. If you add a new state (e.g., `Refunded`) but forget to handle it in a `switch`, your code compiles fine and silently hits the default branch. **Mitigation**: Use linters like [`exhaustive`](https://github.com/nishanths/exhaustive) to catch missing cases, or always include a `default` branch that panics/returns an error with the unhandled type name.

### 2.4 Separation of Decision and Execution

Separate **what to do** (pure logic) from **actually doing it** (I/O, database, network).

```go
// Decision layer — pure, testable
func DecideActions(user User, product Product) []Action {
    if user.Balance < product.Price {
        return []Action{RejectAction{Reason: "insufficient funds"}}
    }
    return []Action{
        DeductBalanceAction{Amount: product.Price},
        SendEmailAction{To: user.Email, Subject: "Purchase confirmed"},
    }
}

// Execution layer — impure, does actual I/O
func Execute(actions []Action) {
    for _, a := range actions {
        switch act := a.(type) {
        case DeductBalanceAction: db.Deduct(act.Amount)
        case SendEmailAction:    email.Send(act.To, act.Subject)
        case RejectAction:       log.Warn(act.Reason)
        }
    }
}
```

**Benefits**:
- Test the decision logic without a database.
- Log the entire action list for auditing before execution.
- Implement "dry run" mode by skipping the execution step.
- Wrap all actions in a database transaction for atomicity.

---

## 3. When to Use FP Techniques

Use FP when you see these **signals** in your code:

| Signal | Description |
|---|---|
| **Ghost fields** | A struct has 10 fields, but half are empty depending on state. |
| **Defensive checks everywhere** | Every function starts with `if user.Status != X { return error }`. |
| **Deep nesting** | More than 3 levels of `if-else` in a loop or function. |
| **High-risk logic** | Code involving money, permissions, or security-critical state transitions. |
| **Hard-to-test code** | You need a real database or network to test a business rule. |
| **Long workflows** | Multi-step processes (e.g., order lifecycle with 5+ stages). |
| **Concurrency** | Multiple goroutines/threads accessing shared data. |
| **Multi-branch returns** | A function can return success, partial failure, retry, redirect, etc. — more than just `(result, error)`. |

### Concrete scenarios where FP shines:

- **State machines**: User account lifecycle (Inactive → Active → Suspended → Deleted).
- **Complex business rules**: Tax calculations, discount engines, eligibility checks.
- **Data pipelines**: Filter → Transform → Aggregate over collections.
- **Interleaved read-write workflows**: "Read DB → decide → write DB → read again → decide again."

---

## 4. When to Stick with OOP / Imperative Style

| Scenario | Recommendation |
|---|---|
| Simple CRUD operations | Use plain structs and `if err != nil`. |
| Logic is < 100 lines with ≤ 2 states | `if-else` is perfectly fine. |
| Prototyping / sketching | Start simple, refactor later. |
| System architecture decisions | Use OOP: define modules, interfaces, service boundaries. |
| Managing stateful resources | Connection pools, caches, servers — OOP's sweet spot. |
| Early-stage code where business rules are still changing | Avoid over-engineering with too many types. |

**Key principle**: Don't introduce FP patterns for their own sake. Use them as a **precision tool** for the most complex and dangerous parts of your codebase.

---

## 5. When FP Makes Things Worse

FP is not universally better. Here are real situations where applying FP techniques actively hurts your codebase:

### 5.1 Team Familiarity

If nobody on the team has worked with FP patterns, introducing sealed interfaces, `[]Action` return types, and higher-order function pipelines creates code that is **harder to maintain**, not easier. The maintenance cost of "clever" code that only one person understands outweighs its theoretical safety benefits.

**Guideline**: Introduce FP patterns **incrementally**. Start with pure functions and immutability (easy to understand). Only introduce type-based state modeling or pipelines once the team has absorbed the basics.

### 5.2 Debugging Complexity

Stack traces through chains of closures, higher-order functions, and lazy iterators are significantly harder to read than flat imperative code:

```
panic: runtime error: index out of range

goroutine 1 [running]:
main.Map[...].func1(0x140000...)
    pipeline.go:18 +0x5c
main.Filter[...].func1(0x140000...)
    pipeline.go:10 +0x8c
main.main()
    main.go:42 +0x1a0
```

Compare with the imperative equivalent where the crash points to a single obvious line in a `for` loop.

**Guideline**: Keep pipeline chains **short** (3-4 steps max). Give each step a named function with a clear name rather than inline lambdas.

### 5.3 Performance-Critical Hot Paths

Even with Go 1.23 iterators and C++20 views, closure-based pipelines carry overhead from function call indirection that prevents some compiler optimizations (e.g., vectorization, loop unrolling). For code processing millions of items where every nanosecond matters, a hand-written `for` loop with in-place mutation will be faster.

**Guideline**: Use pipelines for **business logic clarity**. Use imperative loops for **performance-critical inner loops**. Benchmark before choosing.

### 5.4 Accidental Complexity from Over-Typing

Splitting one struct into 8 state-specific types when the business only has 2-3 meaningful distinctions creates a **type explosion** that no one wants to navigate. More types mean more transition functions, more boilerplate, and more surface area for mistakes.

**Guideline**: Only create distinct types when different states have **different fields** or **different allowed operations**. If two states have the same fields and the same behavior, they don't need to be separate types.

### 5.5 Forced Purity in an I/O-Heavy World

Some code is 90% I/O orchestration — calling microservices, reading configs, writing logs. Trying to force this into a pure functional core produces a thin "yolk" wrapped in a massive "shell," with all the data plumbing overhead but little testability gain.

**Guideline**: The "functional core, imperative shell" pattern pays off when there is **meaningful decision logic** to extract. If a function is just "fetch A, then fetch B, then save C," leave it imperative.

---

## 6. Practical Patterns

### 6.1 State as Types (Algebraic Data Types in Go)

Instead of a status integer, define a separate type for each state. Each type holds only the data relevant to that state.

```go
// The unexported isAccount() method makes this a "sealed" interface:
// only types in this package can implement it. This gives you bounded,
// reviewable type switches.
type Account interface {
    GetID() string
    isAccount()
}

type InactiveAccount struct {
    ID             string
    ActivationCode string
}
func (a *InactiveAccount) GetID() string { return a.ID }
func (a *InactiveAccount) isAccount()    {}

type ActiveAccount struct {
    ID      string
    Balance float64
}
func (a *ActiveAccount) GetID() string { return a.ID }
func (a *ActiveAccount) isAccount()    {}

// Only ActiveAccount has Deposit — calling it on InactiveAccount
// is a compile error, not a runtime check you might forget.
func (a *ActiveAccount) Deposit(amount float64) {
    a.Balance += amount
}
```

### 6.2 Avoiding Shared-Field Duplication: Two Approaches

Section 6.1 duplicates the `ID` field and `GetID()` method across every state type. For 2-3 states this is fine. When the base data grows large or you have many states, you have **two alternatives** — pick one, don't mix them.

#### Approach A: Embedded base struct (concise, slightly less safe)

Embed a shared `BaseAccount` struct. Each state inherits its fields and methods automatically.

```go
type BaseAccount struct {
    ID    string
    Email string
}
func (b *BaseAccount) GetID() string    { return b.ID }
func (b *BaseAccount) GetEmail() string { return b.Email }

type ActiveAccount struct {
    BaseAccount     // embedded — inherits GetID, GetEmail
    Balance float64
}
func (a *ActiveAccount) isAccount() {} // still need the seal
```

**Trade-off**: `BaseAccount` itself satisfies `GetID() string` and `GetEmail() string`. As long as your `Account` interface includes the unexported `isAccount()` seal (which `BaseAccount` does **not** implement), `BaseAccount` cannot be passed where `Account` is expected. The seal is what protects you.

#### Approach B: Explicit delegation (more boilerplate, fully safe)

The base type uses **different method names** so it can never accidentally satisfy the public interface, even if the seal is forgotten.

```go
// Internal "parts" — method names deliberately don't match the interface
type userFields struct {
    id    string
    email string
}
func (f *userFields) fetchID() string    { return f.id }
func (f *userFields) fetchEmail() string { return f.email }

type User interface {
    GetID() string
    GetEmail() string
}

// Concrete state — explicitly wires fields to the interface
type ActiveUser struct {
    fields  userFields
    Balance float64
}
func (u *ActiveUser) GetID() string    { return u.fields.fetchID() }
func (u *ActiveUser) GetEmail() string { return u.fields.fetchEmail() }
```

**Trade-off**: Each state type must write trivial wrapper methods. In return, the base type is **physically incapable** of satisfying the interface, no seal required.

#### Which to choose?

| Use Approach A (embed + seal) | Use Approach B (explicit delegation) |
|---|---|
| 3+ states sharing many fields | Few states, or interface used as a hard security boundary |
| Team comfortable with Go embedding | You want maximum safety with minimum reliance on conventions |
| Default choice for most projects | High-stakes domains (auth, billing) where interface misuse is unacceptable |

### 6.3 State Transition Functions (Guarding the Gate)

Transition functions are the **only** way to move between states. They must enforce:

1. **Input validation**: Is the source state valid for this transition?
2. **Condition checks**: Are external parameters (activation code, payment proof) valid?
3. **Atomic initialization**: All fields of the new state must be fully populated.
4. **Error returns**: Always return `(NewState, error)`. Never return a half-built object.

```go
func Activate(user *InactiveAccount, code string) (*ActiveAccount, error) {
    if user.ActivationCode != code {
        return nil, errors.New("invalid activation code")
    }
    return &ActiveAccount{
        fields:  user.fields,
        Balance: 0, // explicitly initialized
    }, nil
}
```

### 6.4 Functional Core, Imperative Shell

Structure your program like an egg:

| Layer | Role | Characteristics |
|---|---|---|
| **Yolk** (Core) | Decision logic | Pure functions, no I/O, easy to test |
| **White** (Adapters) | Abstractions | Interfaces for Repository, Gateway, etc. |
| **Shell** (Outer) | I/O execution | Reads DB, calls core, writes DB, sends email |

```go
// Shell (impure — does the I/O legwork)
func WithdrawHandler(uid string, amount float64) error {
    user := db.GetUser(uid)                   // 1. Fetch
    newUser, err := DeductBalance(user, amount) // 2. Decide (pure)
    if err != nil {
        return err
    }
    db.Save(newUser)                           // 3. Execute
    email.Send(uid, "Withdrawal successful")
    return nil
}

// Core (pure — testable without any infrastructure)
func DeductBalance(user User, amount float64) (User, error) {
    if user.Balance < amount {
        return User{}, errors.New("insufficient funds")
    }
    user.Balance -= amount
    return user, nil
}
```

### 6.5 State Machine Dispatcher

When you have many states, use a single-entry dispatcher instead of scattered transition functions:

```go
func (m *Machine) Transition(current Account, event Event) (Account, error) {
    switch a := current.(type) {
    case *InactiveAccount:
        return handleInactive(a, event)
    case *ActiveAccount:
        return handleActive(a, event)
    case *SuspendedAccount:
        return handleSuspended(a, event)
    }
    return current, errors.New("unknown state")
}
```

**Benefits**: All transitions are physically organized together. Adding a new state is straightforward — you know exactly where to add code.

---

## 7. Pipeline / Stream Processing

FP's filter-map-reduce pattern works like UNIX pipes: each step is independent, composable, and reusable.

### When to use pipelines:
- Loop body has **3+ levels of nested `if`** statements.
- The same filtering/transformation logic is needed in **multiple places**.
- Data volumes are moderate (a few thousand records) — **prefer readability** over micro-optimization.
- You want to **add/remove processing steps** easily as requirements change.

### Go 1.23+ Iterators (zero allocation)

```go
import "iter"

func Filter[V any](seq iter.Seq[V], test func(V) bool) iter.Seq[V] {
    return func(yield func(V) bool) {
        for v := range seq {
            if test(v) {
                if !yield(v) { return }
            }
        }
    }
}

func Map[In, Out any](seq iter.Seq[In], transform func(In) Out) iter.Seq[Out] {
    return func(yield func(Out) bool) {
        for v := range seq {
            if !yield(transform(v)) { return }
        }
    }
}

// Usage — lazy, zero intermediate allocations
pipeline := Map(Filter(slices.Values(users), isActive), toUpperName)
for name := range pipeline {
    fmt.Println(name)
}
```

**Why zero cost**: Lazy evaluation — no computation happens until you iterate. The compiler inlines the closures into a single efficient loop. No intermediate slices are created.

### C++20 Ranges (native pipe syntax)

```cpp
auto results = users
    | std::views::filter([](const User& u) { return u.active; })
    | std::views::filter([](const User& u) { return u.age > 18; })
    | std::views::transform([](const User& u) { return u.name; });

for (const auto& name : results) {
    std::cout << name << std::endl;
}
```

| Feature | Go 1.23 Iterators | C++20 Ranges |
|---|---|---|
| **Syntax** | Nested function calls | Native pipe operator `\|` |
| **Performance** | Closure inlining | Template expansion, zero-cost abstraction |
| **Stdlib support** | Nascent | Mature, rich toolbox (`take`, `drop`, `reverse`, etc.) |
| **Ease of use** | Simple, quick to learn | Powerful but complex error messages |

### When NOT to use pipelines

Pipelines shine for **pure** data transformations (filter, map, reduce). They become counter-productive when each step has **side effects**:

```go
// BAD — side effects hidden inside a pipeline make it hard to reason about
//        order of execution, error handling, and partial failure
pipeline := Map(Filter(users, isActive), func(u User) User {
    db.UpdateLastSeen(u.ID)   // side effect buried in a "transform"
    metrics.Increment("seen") // another hidden side effect
    return u
})
```

If each iteration step writes to a database, calls an API, or updates a counter, use a plain `for` loop instead. The imperative version makes the side effects **visible and sequential**, which is exactly what you want when debugging "why did this API get called twice?"

---

## 8. The Hybrid Approach: OOP Skeleton + FP Core

The most effective modern architecture combines both paradigms:

```
┌─────────────────────────────────────────────┐
│  OOP Layer (Skeleton)                       │
│  - Structs, interfaces, modules             │
│  - System boundaries & responsibilities     │
│  - Lifecycle management                     │
│                                             │
│  ┌───────────────────────────────────────┐  │
│  │  FP Layer (Core Logic)                │  │
│  │  - Pure functions                     │  │
│  │  - Immutable data transformations     │  │
│  │  - Type-safe state transitions        │  │
│  │  - Pipeline processing                │  │
│  └───────────────────────────────────────┘  │
└─────────────────────────────────────────────┘
```

**Decision heuristic**:
- *"Am I designing how the system is composed?"* → Use OOP thinking.
- *"Am I writing how this operation is performed?"* → Use FP thinking.

---

## 9. End-to-End Refactoring Example

This section shows the same feature evolving through three phases, so you can see **when** and **why** FP techniques get introduced — not upfront, but in response to real pain.

### The Feature: User Withdrawal

A user requests a withdrawal. The system must check balance, apply fees, deduct, and notify.

### Phase 1: Imperative Sketch (Day 1)

Fast, simple, ships today:

```go
func Withdraw(uid string, amount float64) error {
    user, err := db.GetUser(uid)
    if err != nil {
        return err
    }
    if user.Status != 1 { // 1 = Active
        return errors.New("user not active")
    }
    fee := 0.0
    if amount > 10000 {
        fee = amount * 0.01
    }
    if user.Balance < amount+fee {
        return errors.New("insufficient funds")
    }
    user.Balance -= (amount + fee)
    if err := db.Save(user); err != nil {
        return err
    }
    email.Send(user.Email, "Withdrawal successful")
    return nil
}
```

**This is fine.** Logic is short, states are few, you can hold it all in your head.

### Phase 2: Pain Signals Appear (Month 3)

New requirements arrive: VIP users get fee waivers, suspended users need a different error, a compliance audit needs to log every withdrawal decision, and QA keeps finding bugs because tests require a live database.

The function balloons to 80+ lines with nested `if-else` chains. A bug ships: a suspended user got charged because someone checked `Status != 1` but forgot that `Status == 3` (suspended) should also be rejected differently from `Status == 2` (deleted).

### Phase 3: Targeted FP Surgery

**Step 1 — State as types** (eliminate ghost fields and status checks):

```go
// Shared fields, embedded into each state (Approach A from Section 6.2)
type BaseAccount struct {
    ID    string
    Email string
}
func (b *BaseAccount) GetID() string    { return b.ID }
func (b *BaseAccount) GetEmail() string { return b.Email }

type UserAccount interface {
    GetID() string
    GetEmail() string
    isAccount() // sealed: only types in this package can implement
}

type ActiveUser struct {
    BaseAccount
    Balance float64
    IsVIP   bool
}
func (u *ActiveUser) isAccount() {}

type SuspendedUser struct {
    BaseAccount
    Reason string
}
func (u *SuspendedUser) isAccount() {}
```

Now `Withdraw` can only accept `*ActiveUser`. Passing a suspended user is a **compile error**, not a forgotten `if` check.

**Step 2 — Pure decision function** (testable without DB):

```go
type WithdrawResult struct {
    NewBalance float64
    Fee        float64
}

func CalculateWithdrawal(user ActiveUser, amount float64) (WithdrawResult, error) {
    fee := 0.0
    if !user.IsVIP && amount > 10000 {
        fee = amount * 0.01
    }
    total := amount + fee
    if user.Balance < total {
        return WithdrawResult{}, fmt.Errorf(
            "insufficient funds: need %.2f, have %.2f", total, user.Balance,
        )
    }
    return WithdrawResult{
        NewBalance: user.Balance - total,
        Fee:        fee,
    }, nil
}
```

This function is pure: no DB, no email, no side effects. You can write 50 test cases covering VIP, non-VIP, edge amounts, exact balance — all running in microseconds.

**Step 3 — Imperative shell** (orchestrates I/O):

```go
func WithdrawHandler(uid string, amount float64) error {
    account, err := db.GetAccount(uid) // returns UserAccount interface
    if err != nil {
        return err
    }

    active, ok := account.(*ActiveUser)
    if !ok {
        return fmt.Errorf("cannot withdraw: user is %T", account)
    }

    result, err := CalculateWithdrawal(*active, amount) // pure
    if err != nil {
        audit.Log(uid, "withdrawal_rejected", err.Error()) // audit trail
        return err
    }

    active.Balance = result.NewBalance
    if err := db.Save(active); err != nil {
        return err
    }
    audit.Log(uid, "withdrawal_ok", fmt.Sprintf("amount=%.2f fee=%.2f", amount, result.Fee))
    email.Send(active.GetEmail(), "Withdrawal successful")
    return nil
}
```

### What Changed and Why

| Aspect | Phase 1 | Phase 3 |
|---|---|---|
| Status checks | Manual `if status != 1` everywhere | Compile-time: wrong type → won't compile |
| Fee logic | Mixed with DB calls | Isolated pure function, 50 unit tests |
| Audit trail | Not possible without running full flow | Log the decision result before execution |
| Testing | Requires live DB | `CalculateWithdrawal` needs zero infrastructure |
| Adding new states | Edit every function that checks status | Add a new type; compiler flags missing `switch` cases |

> **Key takeaway**: Phase 1 was the right choice on Day 1. Phase 3 was the right choice on Month 3. The mistake is doing Phase 3 on Day 1 (over-engineering) or staying in Phase 1 at Month 12 (under-engineering).

---

## 10. Evolutionary Design: When to Introduce FP Techniques

**Do not** define dozens of types upfront. Follow an evolutionary approach:

### Phase 1: Sketch (Get it working)
- One struct + an `int` status field.
- Simple `if-else` logic.
- Focus: understand the business, ship fast.

### Phase 2: Recognize Pain Signals
Refactor when you notice:
- **Ghost fields**: Half the struct fields are empty depending on state.
- **Defensive checks everywhere**: Every function starts with `if status != X`.
- **Real bugs**: Someone actually performed an operation in an invalid state.

### Phase 3: Targeted Surgery
Extract only the **high-risk** logic and apply FP patterns:
- Split the monolithic struct into state-specific types.
- Write transition functions with proper validation.
- Separate decision logic from I/O.

**Rule of thumb**: Treat FP techniques as a **precision instrument**, not a default. Reserve them for the most complex, highest-risk parts of your codebase (payment flows, permission checks, multi-step workflows).

---

## 11. Quick Decision Reference

| Your Situation | Recommended Approach |
|---|---|
| Simple read-modify-write | Imperative. `if err != nil` is fine. |
| CRUD with ≤ 2 states | Plain struct with status field. |
| Early prototype, requirements still changing | Imperative. Refactor when pain signals appear. |
| Team unfamiliar with FP patterns | Imperative + pure functions only. Introduce typed states gradually. |
| Performance-critical inner loop (millions of items/sec) | Imperative `for` loop with in-place mutation. |
| Pure I/O orchestration ("fetch A, then B, then save C") | Imperative. No meaningful logic to extract into a pure core. |
| Organizing 50+ files into modules | OOP: interfaces, packages, service boundaries. |
| Managing long-lived resources (connection pools, caches) | OOP: structs with lifecycle methods. |
| Struct with many "sometimes valid" fields | **FP**: Split into state-specific types. |
| `if-else` nesting > 3 levels in business logic | **FP**: Type dispatch via `switch v.(type)`, or pipeline. |
| Logic involving money or permissions | **FP**: Pure decision function + typed state transitions. |
| Multi-step workflow (5+ stages) | **FP**: State machine with typed states. |
| Testing requires real DB/network | **FP**: Extract pure core, inject dependencies. |
| Concurrent data access to shared state | **FP**: Immutable data, no locks needed. |
| Pure data transformation over collections | **FP**: Pipeline (filter/map/reduce). |
| Data transformation with per-step side effects | Imperative. Pipelines hide side effects — keep them visible. |
| Code that will be maintained for 2+ years by multiple people | **FP** (where logic is non-trivial). Invest in type safety now. |

---

## Summary: Five Practical Principles

1. **Separate logic from I/O**: Never do business decisions and database calls on the same line. Read data → decide (pure) → execute I/O.

2. **Make illegal states unrepresentable**: Use distinct types for distinct states. Let the compiler enforce business rules instead of relying on `if` checks.

3. **Turn side effects into data**: Complex logic should return an `[]Action` list (a "script"), not directly call `db.Update()`. A dedicated executor runs the script.

4. **Embrace pure functions**: Core logic should depend only on inputs and return deterministic outputs. This makes testing trivial and concurrency safe.

5. **Trade local complexity for global simplicity**: A few extra `type` definitions cost minutes to write but save hours of debugging. Flat `switch` statements are easier to audit than nested `if-else` chains.

> FP doesn't make programs more complex — it physically separates **thinking** (decisions) from **doing** (execution). When a piece of code is hard to change, it's usually because these two concerns are tangled together.
