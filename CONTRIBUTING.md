# Contributing

Bug reports and focused pull requests are welcome.

## Setup

Go 1.22 or newer. `make smoke` also needs `bash` and `python3` (it starts a throwaway TCP
listener).

```sh
make build   # bin/hostwatch
make test    # go test -race ./...
make vet     # go vet ./...
make smoke   # end-to-end: a local listener must show UP, then DOWN once it is closed
```

CI runs `go vet`, `go test -race`, `make smoke` and a Docker build on every push and pull
request. Run the first three locally before you open one, and check formatting with
`gofmt -l .` (it must print nothing).

## Layout

- `cmd/hostwatch`: flags, output formats and the process exit code.
- `internal/checker`: the concurrent TCP dial logic, with an injectable dialer so it is tested
  without a network.
- `internal/hosts`: parsing of targets and host files.

## Guidelines

- Standard library only; please do not add dependencies.
- Behaviour changes come with tests. Network behaviour is tested through the injectable dialer,
  not against real hosts.
- Keep commits focused, with a short imperative subject in the existing
  `type(scope): summary` style (`feat(cli): ...`, `fix(cli): ...`, `docs: ...`).
- Security issues: do not open a public issue; use GitHub's private vulnerability reporting
  on the repository.
