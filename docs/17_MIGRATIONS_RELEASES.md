# Migrations, Versioning and Releases

## Versioning

Semantic Versioning.

Before 1.0:

- breaking API/config changes are permitted
- database upgrade safety is still required

## Migration system

Embedded numbered SQL migrations:

```text
internal/db/migrations/
  001_foundation.sql      # M0: system_settings
  002_auth.sql            # M1: users (+ UI prefs), sessions, passkeys, audit_events
  003_monitors.sql        # M2: monitors, monitor_pauses, http config, secrets, tags, check_results,
                          #     minimal notification_profiles (FK target)
  004_incidents.sql       # M3: incidents (+ notification state), incident_events,
                          #     maintenance_windows; opens an incident for every
                          #     monitor that is DOWN at upgrade time
  005_monitor_types.sql   # M4: tcp/icmp/dns/heartbeat config
  006_notifications.sql   # M5: channels, full profiles, routes, deliveries, tls_warnings
  007_aggregates.sql      # M6: check_aggregates
  008_status_pages.sql    # M7: pages, groups, page monitors, hosts
  009_themes.sql          # M8: Clear themes, Ambient light
  010_saved_views.sql     # M8: saved_views
```

One migration per milestone, created with the milestone that first needs the tables. `spec/schema.sql` is the consolidated end-state reference; the migrations are authoritative.

Rules:

- append-only
- never edit an already-released migration
- schema version recorded in the DB
- migrations run at startup
- pre-migration backup mandatory

Runner behaviour (built, `internal/db/migrate.go`):

- Migration files are `NNN_name.sql`, numbered contiguously from 001. Each runs in its own transaction and is recorded in `schema_migrations`.
- Before applying anything to a database that already has tables, the runner writes `<data dir>/backups/pre-migration-<app version>-<UTC timestamp>.db` with `VACUUM INTO`. If that fails, nothing is migrated and startup aborts.
- The only exception is a brand-new empty database, which has nothing to back up.
- A database whose recorded version is newer than the binary knows is refused untouched (downgrade = restore the pre-upgrade backup).
- A failed migration rolls back its own transaction; earlier migrations in the same run stay applied.

## Downgrade

No reverse migrations.

Downgrade procedure:

1. Stop the new version.
2. Restore the pre-upgrade backup.
3. Run the previous binary/container.

## Release model

**The owner decides when; the release workflow does the building and uploading** (decision P0-18, amended 2026-11-25).

- The tag `vX.Y.Z` is created, signed and pushed by the owner, by hand. Nothing on `master` publishes.
- The push of that tag runs `.github/workflows/release.yml`: GoReleaser (`.goreleaser.yaml`) builds the archives, `checksums.txt` and an SBOM per archive and publishes the GitHub release; a second job builds the `Dockerfile` for linux/amd64 and linux/arm64 and pushes it to `ghcr.io/drilonrecica/sinjal` (`X.Y.Z`, `X.Y`, `latest`; a `-rc.N` tag is a pre-release and gets neither `X.Y` nor `latest`).
- The workflow uses only its own `GITHUB_TOKEN` (`contents: write` for the release, `packages: write` for the image). No repository secret exists.
- The signature over `checksums.txt` and the Homebrew formula stay with the owner, after the release exists.

The step-by-step procedure is `27_MANUAL_RELEASES.md`.

## Local release build

`make release-local` runs the same GoReleaser build as the workflow, as a snapshot (`--snapshot --skip=publish`), into `dist/`, and renders the Homebrew formula from it. It needs goreleaser and syft and publishes nothing.

Output:

```text
dist/
  sinjal_<version>_linux_amd64.tar.gz      # + darwin, arm64
  sinjal_<version>_<os>_<arch>.tar.gz.sbom.json
  checksums.txt
  metadata.json
  sinjal.rb                                 # the Homebrew formula
```

## Official architectures

Binaries: linux and darwin, amd64 and arm64 (`CGO_ENABLED=0`; the SQLite driver is pure Go). Image: linux/amd64 and linux/arm64.

Other builds may work but are not guaranteed in v1.

## Supply-chain artifacts

- checksums
- SBOM
- signatures

Do not add runtime complexity for release tooling.

Tooling (decision P0-17):

- checksums: GoReleaser's `checksums.txt` (SHA-256 over every archive and SBOM)
- SBOM: one SPDX JSON per archive, made by syft during the GoReleaser build (`sboms:` in `.goreleaser.yaml`); listed in `checksums.txt`
- signature: `ssh-keygen -Y sign -n sinjal-release` by the owner over the published `checksums.txt`, uploaded to the release as `checksums.txt.sig`; the tag is signed with the same key (`git tag -s` with `gpg.format=ssh`)
- signing key: a **dedicated Ed25519 release key**, not a login key; generated and stored privately by the owner; never in CI
- public key: `docs/release-signing/allowed_signers`

Verifying a release:

```bash
sha256sum -c --ignore-missing checksums.txt
ssh-keygen -Y verify -f allowed_signers -I release@sinjal -n sinjal-release \
  -s checksums.txt.sig < checksums.txt
```

No external signing service, transparency log or keyless OIDC flow.

## Change log

`CHANGELOG.md` (Keep a Changelog). The release workflow refuses a tag whose version has no dated `## [X.Y.Z] - YYYY-MM-DD` section. The GitHub release's own notes are generated from the commits since the previous tag, grouped by conventional-commit type, and link to the CHANGELOG section.

Release notes:

- features
- fixes
- migrations
- breaking changes
- rollback notes if relevant
