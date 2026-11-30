# Useful Go commands

```bash
go version                 # Check installed Go version
go run ./01-go-basics      # Run one example
go test ./...              # Run all tests
go test -race ./...        # Detect data races in tests
go test -bench=. ./24-benchmarks
go vet ./...               # Run static checks
gofmt -w .                 # Format Go source
go mod tidy                # Clean module dependencies
go build ./...             # Compile all packages
```