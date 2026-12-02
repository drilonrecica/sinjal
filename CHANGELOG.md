# Changelog

All notable changes to Sinjal are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and Sinjal uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Before 1.0, a minor version may change configuration, the API or the database schema; such changes are called out here. A release that includes a migration can only be undone by restoring the pre-upgrade backup Sinjal writes before migrating.

## [Unreleased]

The first release. Everything below is new.

### Added

- **Monitors.** Five types: HTTP(S) with method, headers, authentication, body, a status expression (default `200-399`), body and JSON-path assertions and TLS metadata; TCP port; ping (ICMP, unprivileged sockets first, a clear permission error otherwise); DNS (A, AAAA, CNAME, MX, TXT, NS, from the system resolvers or a chosen one, with expected values matched `all` or `any`); and heartbeat, a push URL shown once, with an expected interval and grace.
- **Checking engine.** A scheduler with a worker pool (`SINJAL_WORKERS`), a pooled HTTP client, a state machine with a confirmation retry before DOWN (every 30 s, retry after 5 s, DOWN after two failures, UP after one success), restore of every monitor's state at startup, and pause/resume.
- **Incidents.** A durable incident per outage with a timeline and notes, flapping detection as an overlay on the real state, maintenance windows (one-time, daily, weekly) that can silence notifications, parent dependencies so one root cause raises one alert, and uptime both raw and adjusted for maintenance.
- **Notifications.** Email (SMTP), Discord, Telegram and webhooks; channel settings encrypted at rest; notification profiles with quiet hours; a dispatcher with retries and per-channel health; unresolved-outage reminders; TLS expiry warnings; "Send test notification" and an incident simulator; a critical bypass.
- **History.** Response-time charts and uptime from 24 hours up to a year. Raw results are kept for 7 days, then rolled up into 5-minute, hourly and daily buckets by a daily job, which also runs `PRAGMA optimize`.
- **Status pages.** As many as needed, each in one of four layouts: Sentence (the default, a plain-language headline), Signal (a status lamp and service cards), Heartline (24-hour response pulses) and Logbook (a 90-day calendar and an incident log). Public, signed-in only, password-protected or unlisted (`/s/<token>`); custom hostnames; logos; published notes; `api.json` and `feed.xml`; the admin API v1. Internal addresses are never shown by default.
- **Interface.** The Clear design system with three themes (Stark, with an optional Ambient light; Terminal; Daylight), compact and comfortable density, Home with a problem strip and recent incidents, the monitor list with beat bars, a monitor form with section summaries and Test now, incident pages, live updates over Server-Sent Events, a command palette (Ctrl/Cmd+K), keyboard shortcuts, search, filters and saved views, motion for state changes, and layouts that work on a phone.
- **Accounts and security.** A one-time setup link to create the admin; passwords with Argon2id; sessions with re-authentication before sensitive actions; TOTP and passkeys; read-only viewer accounts; authorization on every route; CSRF protection; a strict Content Security Policy and security headers; trusted-proxy handling (`SINJAL_TRUSTED_PROXIES`); an audit log; a master key and a secret envelope for everything stored encrypted; `sinjal reset-admin` for account recovery.
- **Running it.** One static binary with an embedded time zone database; one SQLite database with busy retry, numbered migrations and a pre-migration backup (`VACUUM INTO`); configuration from `SINJAL_*` environment variables, unknown ones rejected at startup; `slog` logging as text or JSON; `/healthz` and `/readyz`; `sinjal healthcheck` for the container's health check; a `scratch` Docker image running as a non-root user; a `docker-compose.yaml` ready for Coolify.
- **Releases.** GoReleaser builds for linux and darwin, amd64 and arm64, with `checksums.txt` and an SPDX SBOM per archive; a release workflow on `v*` tags that publishes the GitHub release and pushes the image to `ghcr.io/drilonrecica/sinjal` for amd64 and arm64; a Homebrew formula generator for `drilonrecica/tap/sinjal`.

### Security

- Built with Go 1.27.4 and `golang.org/x/net` v0.63.0 and `golang.org/x/crypto` v0.59.0, which fix the net/http, HTTP/2, crypto/tls, crypto/x509 and net/textproto vulnerabilities `govulncheck` reported against Go 1.27.1 and the earlier modules.

## [0.1.0]

Not tagged yet. When `v0.1.0` is cut, the entries under Unreleased move here under `## [0.1.0] - YYYY-MM-DD`; the release workflow refuses the tag until this heading has its date.

[Unreleased]: https://github.com/drilonrecica/sinjal/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/drilonrecica/sinjal/releases/tag/v0.1.0
