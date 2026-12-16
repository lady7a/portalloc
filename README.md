# portalloc

Hand out free local ports from a fixed range and remember who holds them.
Reservations carry a deadline, so a crashed job never blocks a port for long.

## Quick start

Build the binary and ask for one port:

```sh
go build -o portalloc .
./portalloc --range 9000-9100 --lease 60s --owner build-agent
```

```text
9000
```

Run it again and the next free port comes back, because 9000 is still leased:

```sh
./portalloc --range 9000-9100 --lease 60s --owner build-agent
```

```text
9001
```

Inspect or free reservations:

```sh
./portalloc --list
./portalloc --release 9000 --owner build-agent
```

```text
9001	build-agent	2024-05-01T10:22:41Z
```

## How it works

The allocator loads the state file, drops every lease whose deadline passed,
then walks the range from low to high and takes the first port nobody holds.
The new lease is written back with an atomic rename, so a reader never sees a
half written file.

Leases are advisory: the tool does not bind a socket. Whatever process gets
the port is expected to start listening before the lease runs out.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--range` | `9000-9100` | Inclusive range to search |
| `--lease` | `60s` | Reservation lifetime, Go duration syntax |
| `--state` | `portalloc.state` | Reservation file |
| `--owner` | `$USER` | Name stored on the lease |
| `--release` | `0` | Free this port instead of allocating |
| `--list` | `false` | Print active reservations and exit |

## State file

One tab separated record per line, behind a comment header:

```text
# port	owner	expires_unix
9001	build-agent	1714558961
```

Expired rows are ignored on load and rewritten only when something changes.

## Development

```sh
go vet ./...
go test ./...
```

The package is standard library only, so there is nothing to install.

## Limitations

There is no coordination between machines; the state file is local and best
effort. Two processes racing on the same file can still pick the same port,
which is why a lease is a hint rather than a lock.

Released under the terms in LICENSE.
