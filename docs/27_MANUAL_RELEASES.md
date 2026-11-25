# Release Procedure

The owner decides when a release happens; the release workflow builds and uploads it. The model, artifacts and signing are specified in `17_MIGRATIONS_RELEASES.md` (decision P0-18, amended 2026-11-25).

## Preconditions

- clean git tree on `master`, pushed (`HEAD` is `origin/master`)
- `make lint` and `make test-race` passing, CI green on that commit
- benchmarks reviewed when relevant
- `CHANGELOG.md` has a dated `## [X.Y.Z] - YYYY-MM-DD` section (the workflow refuses the tag without one)
- migration notes reviewed
- version chosen (Semantic Versioning; `X.Y.Z-rc.N` for a candidate)
- `make release-local` builds `dist/` without complaint (a dry run of the same GoReleaser config, as a snapshot)

## Tag

The tag is signed with the dedicated Ed25519 release key (`17_MIGRATIONS_RELEASES.md` "Supply-chain artifacts"), whose public half is in `docs/release-signing/allowed_signers`. Nothing else creates tags.

```bash
git -c gpg.format=ssh -c user.signingkey=~/.ssh/sinjal-release.pub tag -s vX.Y.Z -m "sinjal X.Y.Z"
git -c gpg.ssh.allowedSignersFile=docs/release-signing/allowed_signers verify-tag vX.Y.Z
git push origin vX.Y.Z
```

## What the workflow does

`.github/workflows/release.yml` runs on the pushed `v*` tag, with the workflow's own `GITHUB_TOKEN` and no repository secret:

- `goreleaser` job (`contents: write`): checks the CHANGELOG section, then GoReleaser (`.goreleaser.yaml`) builds `sinjal_X.Y.Z_<os>_<arch>.tar.gz` for linux and darwin, amd64 and arm64, `checksums.txt` and an SPDX SBOM per archive, and publishes the GitHub release with notes generated from the commits since the previous tag. A `-rc.N` tag is marked a pre-release.
- `image` job (`packages: write`): builds the `Dockerfile` for linux/amd64 and linux/arm64 and pushes `ghcr.io/drilonrecica/sinjal:X.Y.Z`, `:X.Y` and `:latest` (a pre-release gets only `X.Y.Z`).

The workflow must NOT:

- run on anything but a `v*` tag
- create tags
- hold a signing key

## Owner review

After the workflow is green, from the GitHub release:

- artifact list and sizes (8 archives and SBOMs, `checksums.txt`)
- `sha256sum -c --ignore-missing checksums.txt` on a downloaded archive
- `sinjal version` prints `sinjal X.Y.Z`
- `docker run --rm ghcr.io/drilonrecica/sinjal:X.Y.Z version`
- clean install, upgrade from the previous version with its pre-migration backup, backup/restore

## Sign

The signature over `checksums.txt` is the owner's, made after the release exists (the key never leaves the owner's machine):

```bash
gh release download vX.Y.Z -p checksums.txt
ssh-keygen -Y sign -f ~/.ssh/sinjal-release -n sinjal-release checksums.txt
ssh-keygen -Y verify -f docs/release-signing/allowed_signers -I release@sinjal -n sinjal-release \
  -s checksums.txt.sig < checksums.txt
gh release upload vX.Y.Z checksums.txt.sig
```

## Homebrew

`brew install drilonrecica/tap/sinjal` installs `Formula/sinjal.rb` from [`drilonrecica/homebrew-tap`](https://github.com/drilonrecica/homebrew-tap), the same tap as igris. GoReleaser's `brews` section is deprecated in 2.x, so `tools/genformula` renders the formula from `tools/genformula/sinjal.rb.tmpl` and a `checksums.txt`; nothing pushes to the tap. A pre-release does not go to the tap.

```bash
make formula VERSION=X.Y.Z CHECKSUMS=checksums.txt    # the file downloaded above; writes dist/sinjal.rb
cd ~/Code/Drilon/homebrew-tap                           # a clone of drilonrecica/homebrew-tap
cp ~/Code/Drilon/open-source/sinjal/dist/sinjal.rb Formula/sinjal.rb
git add Formula/sinjal.rb && git commit -m "sinjal X.Y.Z" && git push
brew update && brew install drilonrecica/tap/sinjal && brew test sinjal
```

To change the formula (description, install steps), edit the template; `go test ./tools/...` renders it from a fake checksums file and `make release-local` writes a preview.

## Undo

Before the tag is pushed: `git tag -d vX.Y.Z`. After: delete the GitHub release and the tag (`gh release delete vX.Y.Z --cleanup-tag`) and the image tags in the package's settings, fix, and tag the next patch version; a published version number is never reused.

## Continuous integration

`.github/workflows/ci.yml` stays check-only (decision P0-18): `make lint` and `make test-race` on push to `master` and `workflow_dispatch`, `permissions: contents: read`, no secrets, nothing uploaded. Both workflows pin third-party actions by full commit SHA. The browser suite (`make test-browser`) and manual notification tests do not run in CI.

CI is a convenience signal. The quality gates in `39_QUALITY_GATES.md` are still run locally before a milestone or release is accepted.

## Rollback note

If a release includes a migration, its release notes must remind users that a downgrade requires restoring the pre-upgrade backup.
