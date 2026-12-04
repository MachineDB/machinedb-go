# MachineDB Go SDK

Official zero-dependency Go client for the MachineDB Agent Memory API (`v1` and `v2`, including M3 semantic proposals, belief lifecycle, explicit conflicts, instruction quarantine/promotion, copy-on-write memory branches, and cryptographic purge certificates).

## Requirements

- Go `1.22+`
- Standard library only (`net/http`, `encoding/json`, `context`)

## Quick Start

1. Provision an encrypted Firecracker project at [https://app.machinedb.ai](https://app.machinedb.ai) and mint an `mdb_live_` (read/write) or `mdb_ro_` (read-only) API key.
2. Connect with `machinedb.NewClient`:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	machinedb "github.com/MachineDB/machinedb-go"
)

func main() {
	client, err := machinedb.NewClient("https://api.machinedb.ai", os.Getenv("MACHINEDB_API_KEY"))
	if err != nil {
		panic(err)
	}
	ctx := context.Background()

	receipt, err := client.IngestEpisode(ctx, machinedb.EpisodeIngestRequest{
		ScopeKey:    "default",
		Actor:       "user",
		ContentType: "text",
		Content:     "Prefer canary deploys in us-east first.",
		EventTime:   time.Now().UTC().Format(time.RFC3339),
		Source:      machinedb.EpisodeSource{Kind: "chat", Reference: "thread-42"},
		Metadata:    map[string]string{"team": "infra"},
	}, "ingest-canary-001")
	if err != nil {
		panic(err)
	}
	fmt.Println("ingested:", receipt.OperationID)
}
```

## Publishing / Mirroring to Public `github.com/MachineDB/machinedb-go`

Because `MachineDB/machinedb-agent` is a private repository, Go users outside the MachineDB GitHub organization cannot run `go get github.com/MachineDB/machinedb-agent/sdk/go` without private git credentials. To publish the Go SDK publicly for `go get github.com/MachineDB/machinedb-go@v0.3.0`:

1. Create an empty public repository `https://github.com/MachineDB/machinedb-go`.
2. Export `sdk/go` cleanly into a release branch of `machinedb-go` (rewriting the module path in `go.mod` to `module github.com/MachineDB/machinedb-go`):

```bash
# From the root of MachineDB/machinedb-agent on a verified main commit:
TMP_MIRROR=$(mktemp -d)
git clone git@github.com:MachineDB/machinedb-go.git "$TMP_MIRROR"
cp -R sdk/go/. "$TMP_MIRROR/"
sed -i.bak 's|^module github.com/MachineDB/machinedb-agent/sdk/go$|module github.com/MachineDB/machinedb-go|' "$TMP_MIRROR/go.mod"
rm -f "$TMP_MIRROR/go.mod.bak"

(cd "$TMP_MIRROR" && go test -v ./... && git add -A && git commit -m "release: v0.3.0" && git tag v0.3.0)
# Review diff & tag, then push when ready to publish:
# (cd "$TMP_MIRROR" && git push origin main --tags)
```

3. Once tagged and pushed, Go's module proxy (`proxy.golang.org`) indexes `github.com/MachineDB/machinedb-go@v0.3.0` automatically.

## Running Tests

```bash
go test -v ./...
```
