# Go Programming: Beginner to Expert

A practical, progressive Go learning repository. Each numbered folder is a small, independent runnable example.
The repository uses the Go standard library so you can begin without installing third-party dependencies.

## Requirements
- Go 1.22 or newer
- Git

## Run an example

```bash
go run ./01-go-basics
go run ./15-closures-and-higher-order-functions
go run ./19-goroutines
```

Run all package tests (as tests are added):

```bash
go test ./...
```

Format all Go files:

```bash
gofmt -w .
```

## Learning path

| Stage | Topics |
|---|---|
| Beginner | 01–08: syntax, types, operators, control flow, functions, collections, strings |
| Intermediate | 09–18: pointers, structs, methods, interfaces, errors, modules, closures, recursion, files, JSON |
| Advanced | 19–24: goroutines, channels, synchronization, context, tests, benchmarks |
| Applied | 25–31: HTTP, networking, databases, concurrency patterns, design, performance, microservices |
| Portfolio | 32: integrated mini-projects |

## Suggested study method
1. Read the example and run it.
2. Predict the output before running it.
3. Change the input and observe the result.
4. Add one edge case.
5. Write the exercise in a separate file or branch.
6. Explain the concept in your own words in the folder README.

## Important
These examples are learning material, not a claim that every example is production-ready.
For real services, add configuration management, structured logging, validation, observability,
security controls, integration tests, and deployment-specific review.

## Topics to deepen
- Go memory model and data races
- Escape analysis (`go build -gcflags=-m`)
- Profiling (`go test -bench .`, `go tool pprof`)
- Fuzz testing (`go test -fuzz=Fuzz`)
- HTTP security, timeouts, graceful shutdown
- Database transactions, migrations, and connection pools
