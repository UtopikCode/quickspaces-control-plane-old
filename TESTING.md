# Testing Guide

## Test Suites

This repository uses Go's built-in test tooling.

### Run all tests

```bash
go test ./...
```

### Run specific package tests

```bash
go test ./internal/handlers
```

### Test file naming

- Unit tests live alongside Go packages
- Files use `_test.go` suffix
- Use `testing` and `httptest` for HTTP handler tests

### Coverage

```bash
go test ./... -coverprofile=coverage.out
```
