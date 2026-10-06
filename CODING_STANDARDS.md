# Coding standards

Before approving review, run from the repository root:

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test ./...
go build ./...
```

All commands must succeed. `gofmt` must print nothing. Report failures; do not approve until resolved.
