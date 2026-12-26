# ADR 0005: Pure-Go builds, a thin Nix flake, and GitHub release artifacts

- Status: Accepted
- Date: 2026-12-26

## Context

vocb should be easy to try, install, and rebuild. The project is distributed
to Linux users through GitHub Releases and to NixOS/home-manager users through
a flake, while Go users should be able to use `go install`. Packaging must not
depend on a developer's `/nix/store` paths or on CGO.

## Decision

- The application builds with `CGO_ENABLED=0`. SQLite comes from the pure-Go
  driver selected in [ADR 0002](0002-english-anchor-and-storage.md).
- `flake.nix` uses `pkgs.buildGoModule` and exposes a default package, a
  default app, and a development shell with Go. It does not hardcode store
  paths. The flake pins nixpkgs in `flake.lock` and is verified with
  `nix build`.
- The binary version is a `main.version` string injected with `-ldflags` in
  release and Nix builds. `go install` builds show `dev`; the command also
  reads a module version from Go build information when one is present.
- A CI workflow runs formatting, vetting, tests, and a build for pushes and
  pull requests. A tag workflow builds Linux `amd64` and `arm64` tarballs,
  includes the license and README, writes `SHA256SUMS`, and attaches them to a
  GitHub Release. GitHub's source archive supplies the source tarball.
- The repository license is GPL-3.0. The full license text ships with the
  source and with release archives.

## Consequences

- Release binaries are larger than a CGO build but have no libc or C runtime
  dependency beyond the kernel, and cross-compiling Linux architectures is
  straightforward.
- The flake's `vendorHash` must be refreshed when Go dependencies change.
- Release tagging is the only publication trigger; local development never
  uploads artifacts.
- The Nix package uses the Go toolchain from its pinned nixpkgs. A Go release
  older than the module's `go` directive cannot build the project.
