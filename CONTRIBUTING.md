# Contributing

Keep changes focused and small. Open an issue first for anything large.

## Setup

```bash
go mod download
```

The UI is native Go built with MyGo; there is no frontend or JavaScript toolchain
to install.

## Before you open a pull request

```bash
make check        # go vet + go test
go build ./...    # compile every package
make build        # production build when packaging or entrypoint code changed
```

Use `make linux`, `make package-linux`, or `make windows` when changing
packaging configuration, scripts, or CI. Format Go files you change with
`gofmt`.

## Branches

- `main` is the released, protected branch. It must stay releasable.
- The integration branch for the current release is `dev/<version>`, for example `dev/v1.2`.
- Work branches come from it: `feat/xxx`, `fix/xxx`, `docs/xxx`, `ui/xxx`.
- Open pull requests against the current `dev/<version>` branch.

## Pull requests

- One focused change per pull request. No unrelated refactors.
- Link the issue or explain why the change is needed.
- Squash merge for feature pull requests.
- Include a screenshot or short recording for visible UI changes.
- Do not include credentials, tokens, personal data, or build artifacts.

## Review

CI must pass and one maintainer must approve.
Changes to auth, keyring, launch, downloader, security, or release code need two maintainers.

## Releases

- Versions use semantic tags such as `v1.0.1` and `v1.1.0`; update `version` in `mygo.json`.
- Release notes cover user-visible changes, platform impact, migration needs, and known limitations.
- Linux packages, AppImage, and tarballs are built by `make package-linux`; the Windows
  portable executable is built by `make windows` and can be signed from the
  `windows-signed-release` workflow dispatch.
- Hotfixes branch from `main` and merge back into the active `dev/<version>` branch.
