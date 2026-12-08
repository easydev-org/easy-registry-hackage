# easy-registry-hackage

The **hackage** protocol plugin for [easy-registry](../easy-registry), a single
plain-HTTP package tree.

hackage has no protocol of its own: a client fetches an index file and then the
artefact it names. That is the path-keyed pull-through cache the
[easy-registry-httpcache](https://github.com/easydev-org/easy-registry-httpcache)
library implements, so this repo is a **thin pin** — its entire code is:

```go
import hcache "github.com/easydev-org/easy-registry-httpcache"

func init() { hcache.Register("hackage") }
```

plus `cmd/registry`, a registry binary that mounts ONLY `hackage` (via
`core/server.Serve`). Keeping one protocol per repo means each tree is
versioned, tested and maintained independently.

## Layout

```
lib.go                 registers exactly one protocol: hackage
cmd/registry/main.go   single-protocol registry binary
ci.py                  the entire CI (gharunner Plan: build/vet/test/race)
.github/workflows/ci.yml  thin caller of gha-runner's orchestrate.yml
```

## Build / run

```sh
go build -o bin/registry ./cmd/registry
bin/registry -listen :8080 -data ./data
```
