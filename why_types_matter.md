# Why Don't Developers Catch These Bugs Earlier?

> A reflection on a common pattern: developers who are good at writing logic but
> uncomfortable using types as a design tool.

This document captures a discussion that came up while working through the
exercises in [`exercises/`](exercises/). The exercises share a theme: most of
the bugs they teach you to fix don't come from bad logic — they come from
**types that allow too many possibilities**. The defensive logic exists only
because the types didn't rule the bad cases out in the first place.

If that resonates with you, read on.

---

## A common observation

> "Most developers are good at writing logic, but bad at defining types."

That captures something real, but it's worth refining. Most developers *can*
define types when asked. The real issue is that they don't **think in types as
a design tool** — they think in types as a place to put fields. There's a
difference:

- **Field-level thinking**: "What data do I need? Stick it in a struct. Done."
- **Type-level thinking**: "What states can this thing be in? What transitions
  are valid? What invariants must hold? Let me design types whose *shape*
  makes the wrong answers unrepresentable."

The first style produces:

```go
type Document struct {
    Status        int
    PublishedAt   time.Time   // valid only when Status == Published
    PublishURL    string      // valid only when Status == Published
    ArchivedAt    time.Time   // valid only when Status == Archived
    ArchiveReason string      // valid only when Status == Archived
}
```

…one bag, every state's fields, runtime checks everywhere. The second style
produces:

```go
type Draft     struct { /* fields valid in Draft only */ }
type Published struct { /* fields valid in Published only */ }
type Archived  struct { /* fields valid in Archived only */ }
```

…three bags, each holding only what's true in that state, and the compiler
catches illegal transitions.

So a sharper version of the original observation:

> **Most developers think types are a description of data; few think of types
> as a tool for ruling things out.**

---

## Why this happens

A few reinforcing causes.

### 1. The dominant teaching path emphasizes behavior, not constraints

You learn `if/else`, loops, and functions first. Types come later as "boxes to
hold data." Almost no curriculum teaches "the goal of designing a type is to
make impossible states *impossible to construct*." That's a separate
intellectual move that most people skip.

### 2. Mainstream OOP languages reward the wrong instincts

Java, Python, C#, JavaScript — the languages most developers learn — all
encourage:

- **One class, mutable, with optional fields**:
  `class Order { customerId, shippedAt?, refundedAt? }`
- **Status fields with constants**:
  `if (order.status == ORDER_SHIPPED) ...`
- **Setters that change state**:
  `order.markShipped(); order.markRefunded();`

This is field-level thinking baked into the language idiom. Sum types and
sealed interfaces exist in those languages now (Java sealed classes, C# records
with pattern matching, TypeScript discriminated unions, Python's `match`), but
they're not the default path — the default is "add a flag, check it later."

Languages that make the other instinct the default — Haskell, OCaml, Rust,
Elm, Scala, F# — are minority languages for most working programmers.

### 3. Logic feels concrete; types feel abstract

When you write logic, you can run it. Tests pass. You see output. Dopamine.

When you spend an hour redesigning types so that *fewer* states are possible,
the visible output is identical — just less code, fewer branches, fewer bugs
*that never happened*. The reward is invisible.

Working programmers reach for the tool that produces visible progress, not the
tool that prevents future invisible bugs. The discipline doesn't get
reinforced.

### 4. Premature mutation

This is the deepest cause. Most people — when starting out — instinctively
think:

> "I'll create the object now and fill in the rest later."

That sentence is the entire bug. The moment you allow "create now, fill in
later," you have a partial object that other code might touch. You need
defensive checks. You need a status flag. You need
`if (order.shippedAt != null) ...` scattered everywhere.

The functional move is to refuse: **don't construct the value until you have
everything to make it valid.** A `Published` doesn't exist until `Publish` is
called with a URL. Once it exists, every field is meaningful. There is no
"shipped without `shippedAt`" because the type doesn't permit it.

This requires inverting how you think about object lifecycle. Instead of
"create empty, mutate over time," you write "transform from one valid value to
another." The type system does the bookkeeping for you. But that inversion is
unfamiliar, and most code is written by people who never made it.

### 5. Types vs tests as competing strategies

Many developers' answer to "how do I prevent bugs?" is **tests**. Tests catch
behavior at runtime. Types catch behavior at compile time, before tests even
run. Both work; they're complementary, not competing — but if you're trained
on tests-first, you reach for a fake DB and a runtime assertion before you
reach for a new type.

A useful heuristic: **a test you write because the type would let something
illegal happen is a hint that the type is wrong**.

---

## The exercises as a microcosm

Each exercise in this repo demonstrates the same shift, applied to a different
flavor of code:

| Exercise | What logic-first does | What type-first does |
|---|---|---|
| 01 — pure functions | Wrap whole thing in mocks; assert end state | Extract pure `CalculateCharge(User, float64)`; test directly |
| 02 — state as types | `if doc.Status != X { return error }` | `Draft`/`Published`/`Archived` distinct types |
| 03 — actions as data | Test side effects through fakes; runtime branching | Return `[]Action`; inspect or interpret |
| 04 — pipeline | 4-level nested for/if/append loop | Filter chain + Map with reusable predicates |
| 05 — immutability | `sync.Mutex` around shared map | Per-goroutine immutable maps + pure `Merge` |
| 06 — state transitions | `Activate(*User)` with scattered runtime checks | `Activate(InactiveUser, code, now) (ActiveUser, error)` |

In every case, the logic-first solution *works*. It just costs more — more
tests, more mocks, more vigilance, more bugs ten months from now when someone
forgets a check.

---

## The deeper truth

> **Most code is written under the implicit assumption that any value of any
> type might be in any state. The codebase then spends most of its energy
> defending against that assumption — runtime checks, null guards, status
> flags, defensive copies, mock-heavy tests. Type-driven design rejects the
> assumption: it makes the type a proof that the value is in a specific state.
> The defensive code disappears because the situations it defended against can
> no longer occur.**

That's not a "skill at defining types" issue. It's a **mindset issue about
what the compiler is for**. The compiler isn't there to check syntax. It's
there to enforce invariants you've encoded in your types. The more invariants
you encode, the more bugs the compiler eliminates without anyone writing a
test.

Most developers treat the compiler as a syntax-checker. Few treat it as a
theorem prover for the rules of their domain. The difference between those two
stances is what these exercises are training.

---

## A concrete diagnostic

Next time you're reviewing code (your own or someone else's), ask these four
questions:

1. **Are there fields that are nil / zero / empty "depending on state"?**
   That's a sum type screaming to get out.

2. **Are there functions that start with `if x.Status != Y` or `if x == nil`?**
   Those preconditions belong in the *type signature*, not the body.

3. **Does this object exist in a "partially constructed" state at any point?**
   That's the moment to insist on atomic construction or smart constructors.

4. **Can two callers misuse this method in incompatible ways?**
   Probably means it's defined on the wrong type.

If you internalize those four questions, you'll catch most of the issues these
exercises target *before* you write the broken version.

---

## Where to go next

- The main guide:
  [`functional_vs_imperative_programming.md`](functional_vs_imperative_programming.md)
- Exercise set: [`exercises/`](exercises/)
- Recommended further reading:
  - "Designing with types" series by Scott Wlaschin
    ([fsharpforfunandprofit.com](https://fsharpforfunandprofit.com/series/designing-with-types/))
  - "Parse, don't validate" by Alexis King
  - "Making Impossible States Impossible" by Richard Feldman (Elm Conf 2016)
  - *Domain Modeling Made Functional*, Scott Wlaschin (book)
