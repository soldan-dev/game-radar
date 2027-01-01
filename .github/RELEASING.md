# Releases in CI

Pushing a `v*` tag builds the Windows binary and publishes a GitHub Release, see `.github/workflows/tag-build.yml`.

The binary is not code-signed, so Windows SmartScreen may warn about an unknown publisher. No secrets need to be configured.

## How the Pipeline Works

1. Build the application with `wails build` using version from the tag via `-ldflags`.
2. Prepare release assets:
   - `game-radar-windows-amd64.exe` (binary),
   - `game-radar-windows-amd64.zip` (archive with binary),
   - `checksums.txt` (SHA256).
3. Publish GitHub Release with auto-generated release notes.
4. GitHub automatically adds source code archives (`zip` and `tar.gz`) to the release.

## Release Notes Template

Automatic release-note categories are configured in `.github/release.yml`.
