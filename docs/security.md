# Security review (7 December 2026)

## Vulnerability scan

Command: `govulncheck ./...`
(install with `go install golang.org/x/vuln/cmd/govulncheck@latest`)

| | Reachable vulnerabilities |
|---|---|
| Before (Go 1.26.2) | 20: 15 in the Go standard library, 4 in `golang.org/x/net`, 1 in `github.com/quic-go/quic-go` |
| After | 0 |

Fix: moved to Go 1.26.11 and updated dependencies (`x/net` 0.62.0,
`quic-go` 0.60.0).

Remaining: [GO-2026-5932](https://pkg.go.dev/vuln/GO-2026-5932) says the
`golang.org/x/crypto/openpgp` package is unsafe. This project uses
`x/crypto` only for `bcrypt` and never imports `openpgp`.

New vulnerabilities are published all the time, so run the scan again after
changing dependencies and now and then in between.

## SQL query review

| Query | How input reaches SQL |
|---|---|
| Note and user lookups, updates, deletes | `?` parameters, or GORM struct and primary-key methods |
| Title search | `?` parameter, with `%`, `_` and `\` escaped |
| Note sorting | Column and direction chosen from a fixed list in the service |
| Refresh tokens | `?` parameters |
| Role migration, user list order | Fixed strings, no input |

## Known limits

- Rate limits are per server and reset on restart.
- Behind a reverse proxy, every client appears to have the proxy's IP until the
  proxy is listed in `SetTrustedProxies`.
- Logout does not cancel an access token already issued (15 minutes at most).
- The API serves plain HTTP. Use HTTPS in front of it outside your machine.
