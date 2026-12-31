# hostwatch

[![CI](https://github.com/lazy-ants/hostwatch/actions/workflows/ci.yml/badge.svg)](https://github.com/lazy-ants/hostwatch/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A small Go CLI that checks TCP reachability of `host:port` targets concurrently and prints a status table.

```
$ hostwatch -f hosts.example
STATUS  LATENCY  TARGET           ERROR
UP      41ms     example.com:443  -
UP      23ms     github.com:22    -
DOWN    0s       127.0.0.1:5432   connect: connection refused
```

Add `-json` for machine-readable output (`[{"target","up","latency_ms","error"}]`).
`ERROR` says why a target is down: refused, timed out or a name that does not resolve.
Flags may appear before or after the targets.

Exit code: `0` all up, `1` at least one down, `2` usage error.

## Install

```bash
./scripts/install.sh            # builds and installs to /usr/local/bin
PREFIX=$HOME/.local ./scripts/install.sh
```

## Usage

```bash
hostwatch example.com:443 [::1]:22
hostwatch -f hosts.example -timeout 2s -workers 16
cat hosts.example | hostwatch -f -
```

## Docker

```bash
docker build -t hostwatch .
docker run --rm hostwatch example.com:443
```

## Development

```bash
make test    # go test -race ./...
make smoke   # end-to-end check with a throwaway listener
```

## License

MIT © Lazy Ants
