# portalloc-cli

Allocate a free TCP port from a local range and persist short leases. Useful for test runners and local services that need a stable port without a central daemon.

## Quick start

```sh
git clone https://github.com/eplih35/portalloc-cli
cd portalloc-cli
go build -o portalloc .
./portalloc --range 9000-9100 --lease 60s
```

Output:

```text
9012
```

Reserve a port with a note:

```sh
./portalloc --range 9000-9100 --lease 90s --note webhook
```

Release it when done:

```sh
./portalloc --range 9000-9100 --release 9012
```

List active leases:

```sh
./portalloc --range 9000-9100 --list
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--range` | required | Inclusive port range, for example `9000-9100`. |
| `--lease` | `60s` | Lease duration; expired reservations are reclaimed. |
| `--state` | `.portalloc.json` | JSON file used to persist reservations. |
| `--release` | `0` | Release the given port. |
| `--list` | `false` | Print active reservations. |
| `--json` | `false` | Emit machine-readable JSON. |
| `--note` | empty | Optional label stored with a new reservation. |

Ports are checked with a short `127.0.0.1` listen before they are reserved. The check is local to the host and is not a firewall or container-level guarantee. Concurrent processes sharing one state file are serialized by file writes, not by a lock.

## Tests

```sh
go test ./...
```
