# Development

Guide for developing the provider.

## Prerequisites

- Go 1.27+
- Kubernetes cluster
- kubectl configured

## Building

```bash
make build
```

## Testing

```bash
make test
```

## Running Locally

```bash
make run
```

## Release Process

The release tag must match the `VERSION` file and point at the tip of
`origin/master` (enforced by `.github/workflows/release.yml`). Bump every
version-bearing reference in the same PR so docs and package metadata do not
lag the published image.

1. From `origin/master`, create a branch such as `chore/release-vX.Y.Z`.
2. Set the new version in **all** of these files (same `vX.Y.Z` string):
   - `VERSION`
   - `package/crossplane.yaml` (`spec.controller.image`)
   - `internal/version/version.go` (default `Version` fallback; build still
     overrides via `-ldflags`)
   - `README.md` (registry badge target and install examples)
   - `docs/getting-started.md` (install command)
3. Move `[Unreleased]` notes into a `## [vX.Y.Z]` section in `CHANGELOG.md`.
4. Open a PR to `master`. Do not tag until it is merged.
5. After merge, tag the **exact** merge commit on `master` and push the tag:

   ```bash
   git fetch origin master
   git checkout master && git reset --hard origin/master
   test "$(cat VERSION)" = "vX.Y.Z"
   git tag -a vX.Y.Z -m "provider-signoz vX.Y.Z"
   git push origin vX.Y.Z
   ```

6. The tag workflow builds and publishes `linux_amd64` and `linux_arm64`
   packages, aliases `latest`, verifies equal digests and both architectures,
   and creates the GitHub Release.

### Version checklist (must stay in lockstep)

| Location | What to update |
| --- | --- |
| `VERSION` | Canonical release string (`vX.Y.Z`) |
| `package/crossplane.yaml` | `spec.controller.image` tag |
| `internal/version/version.go` | Default `Version` string |
| `README.md` | Install / package image tags |
| `docs/getting-started.md` | Install command tag |
| `CHANGELOG.md` | Dated release section |

Leave historical mentions alone (e.g. "fixed in v0.6.8+" in release notes).
The README version badge uses GitHub's latest-release API and does not need a
hardcoded tag.
