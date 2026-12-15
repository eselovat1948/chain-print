# chain-print

A small inspection tool for TLS certificate chains. It opens a handshake,
reads the chain the peer presents, and prints one row per link with subject,
issuer, validity date, and days remaining. Built on the Go standard library
alone, so the binary carries no runtime dependencies.

## Quick start

```
go install github.com/eselovat1948/chain-print@latest
go build -o chain .
./chain example.org:443
```

```
host: example.org:443
fetched: 2024-05-01T12:00:00Z

IDX  SUBJECT         ISSUER            EXPIRES     DAYS  STATUS
0    CN=example.org  CN=R11            2024-07-01  61    valid
1    CN=R11          CN=ISRG Root X1   2035-06-04  4052  valid
```

## Flags

| Flag | Default | Purpose |
| --- | --- | --- |
| `-timeout` | `10s` | Deadline for dial and handshake |
| `-port` | `443` | Port used when the target omits one |
| `-json` | `false` | Emit records as JSON instead of a table |
| `-warn` | `14` | Days remaining before a link is flagged |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Chain printed, all links inside their windows |
| `1` | Dial, handshake, or rendering failure |
| `2` | At least one link expired or inside the warning window |
| `3` | Bad flags or missing target |

## Behaviour notes

The order printed is the order the peer sent, leaf first. Roots held in the
local trust store are not appended; the tool reports only what arrived on the
wire. Chain verification is therefore out of scope, which is deliberate: the
point is to read the raw sequence and each link's validity dates.

Targets without a port inherit `-port`, and a target carrying a scheme is
rejected rather than silently rewritten.

## Tests

```
go test ./...
```

Table tests cover host normalization, the expiry classifier, and both output
renderers. No network access is needed; every case runs against a synthetic
chain.
