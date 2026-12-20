# Advanced Programming 1 — Assignment 1 (Variant 6)

Go module: `github.com/SulukhanAizharykova/ap1-assignment1`

## Structure

```
.
├── go.mod
├── task1/
│   └── main.go              # Task 1: storage and time formatter
└── task2/
    ├── main.go              # Task 2: demonstration
    └── catalog/
        └── catalog.go       # Task 2: package catalog (Book, Store, MemoryStore)
```

## How to run

```bash
go run ./task1
go run ./task2
```

Checks: `gofmt -l .` and `go vet ./...` print nothing.

## Task 1 — Storage and time formatter

Formatting helpers for the e-library that never use magic numbers.

- `KB`, `MB`, `GB`, `TB` are `int64` constants built with `iota`: `1 << (10 * iota)`.
- `SecondsPerMinute` and `SecondsPerHour` are typed `int` constants.
- `HumanSize(bytes int64) string` prints bytes below 1 KB (`512 B`), otherwise the largest fitting unit with two decimals (`1.50 KB`). Negative input gives `invalid`.
- `FormatDuration(seconds int) string` prints `2h 05m 09s`, `5m 09s` or `9s`. Negative input gives `invalid`.
- `ReadingTime(pages int, pagesPerHour float64) (string, error)` converts pages and speed to seconds (rounded with `math.Round`) and formats them. It returns an error for negative pages or a non-positive speed.
- Conversions between `int`, `int64` and `float64` are explicit.

Expected output:

```
0 B | 512 B | 1.50 KB | 5.00 MB
3.00 GB | 1.00 TB | invalid
2h 05m 09s | 5m 09s | 9s | invalid
352 pages at 40 pages/hour: 8h 48m 00s
120 pages at 45 pages/hour: 2h 40m 00s
error: pages per hour must be positive
```

## Task 2 — Catalog store

An in-memory catalog behind the `Store` interface. In week 6 the same interface will get a database implementation, so the rest of the program does not have to change.

```go
type Store interface {
    Add(b Book) (int, error)
    Get(id int) (Book, error)
    List() []Book // sorted by ID
    Update(b Book) error
    Delete(id int) error
}
```

- `MemoryStore` keeps books in a `map[int]Book` and holds the next ID. `var _ Store = (*MemoryStore)(nil)` checks at compile time that it implements `Store`.
- `Add` validates the title, the author and the year (1450–2026), assigns IDs 1, 2, 3, … and marks the book available. A rejected book does not use up an ID.
- Errors for a missing ID wrap `ErrNotFound` with `%w`, so `errors.Is(err, catalog.ErrNotFound)` is true.
- The store never shares slices with callers: `Tags` is copied on `Add`, `Update`, `Get` and `List`. In `main`, changing `tags[0]` after `Add` does not change the stored book.
- `Search`, `TagIndex`, `Borrow` and `Return` use only the `Store` interface, never `MemoryStore` directly.
- `Search` matches the title or the author, ignoring case.

Expected output:

```
added 1 The Gopher's Handbook
added 2 Web Apps with Gin
error: add: title must not be empty
added 3 Concurrency in Practice
added 4 SQL for Everyone
list:
  #1 The Gopher's Handbook    A. Gopher  2026 available [go beginner]
  #2 Web Apps with Gin        D. Coder   2024 available [go web]
  #3 Concurrency in Practice  A. Gopher  2019 available [go concurrency]
  #4 SQL for Everyone         B. Data    2021 available [databases]
search "gopher":
  #1 The Gopher's Handbook    A. Gopher  2026 available [go beginner]
  #3 Concurrency in Practice  A. Gopher  2019 available [go concurrency]
tag beginner     [1]
tag concurrency  [3]
tag databases    [4]
tag go           [1 2 3]
tag web          [2]
borrow 2: <nil>
borrow 2: borrow: book 2 is already borrowed
return 2: <nil>
delete 4: <nil>
get 4: get 4: book not found | is ErrNotFound: true
borrow 9: borrow: get 9: book not found
final list:
  #1 The Gopher's Handbook    A. Gopher  2026 available [go beginner]
  #2 Web Apps with Gin        D. Coder   2024 available [go web]
  #3 Concurrency in Practice  A. Gopher  2019 available [go concurrency]
```

## Design notes

- **Why copy `Tags`?** A slice header points to a shared backing array. Without a copy, a caller could change a stored book without calling `Update`.
- **Why wrap `ErrNotFound`?** The message keeps its context (`get 4: book not found`), and callers can still check the cause with `errors.Is`.
- **Why do the helpers take `Store`?** They work with any implementation, including the database store planned for week 6.
- **Why is `List` sorted?** Map iteration order in Go is random, so sorting by ID makes the output stable.
