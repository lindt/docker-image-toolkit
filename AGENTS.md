# Docker Image Toolkit

Trace a command, copy the files it uses, and write a scratch image.

## Layout

- Go sources are in `src/`. The module path is `golang.org/manitaro/docker-image-toolkit`. Leave that path unchanged.
- Specifications are in `features/`. Steps are in `features/steps/docker.py`.
- The published GitHub repository and the ghcr package are `lindt/docker-image-toolkit`. Pass `-R lindt/docker-image-toolkit` to `gh`. A remote named `origin` may point at `manitaro`; do not push tags or images there.
- The only branch is `main`.

## Checks

CI runs on `ubuntu-latest` (amd64): `bin/test_specification`, `bin/unittest`, `bin/language`, `bin/lint`, and `bin/format`.

- Format is Black 22.3.0 with `--skip-string-normalization --target-version py310`, then `gherkin/format`. Check with `check=1 bin/format`.
- `features/help.feature` is a capture of the real binary. After changing a command's long text or its flags, run `--help` and paste the output. Cobra 1.10.2 sorts flags and realigns the column.
- Expected file lists use amd64 names. The harness rewrites aarch64 paths before comparing. Keep expectations in the amd64 spelling, for example `lib/ld-musl-x86_64.so.1`.
- Run Docker tests on the native architecture. Do not add `--platform` to force qemu or Rosetta. `ptrace` under emulation is unreliable.
- File lists omit `/etc`, `/proc`, `/sys`, `/dev`, and directories.

## Go

New Linux files use `//go:build linux` and this copyright block, with no blank line inside it:

```go
/*
Copyright © 2025 Manitaro
*/
```

Do not run `gofmt` across the tree. Older files such as `src/cmd/root.go` have a blank line inside the copyright block, and `gofmt` removes it. Format only the file you are editing, and restore that blank line if it disappears.

amd64 and arm64 syscall numbers differ. arm64 has no `SYS_OPEN`, `SYS_ACCESS`, or `SYS_STAT`. A syscall that exists on both architectures belongs in the shared Linux file as `unix.SYS_*`.

Do not walk the host root. `scanFindings("/")` and `printOmissions` against `/` hang the unit-test job. Tests use a temporary directory.

`CopyDirectory` follows symlinks with `Stat`, then `Lchown`. Ignore `EPERM` and `EACCES`. Leave that copy on `Stat`.

Scratch has no `PATH`. `ENTRYPOINT` is the first argument exactly as written, such as `/bin/echo`.

`apply --user` takes a numeric id, for example `65534:65534`. It writes `USER` and `COPY --chown`. The printed run command adds `--user`, `--cap-drop=ALL`, and `--security-opt no-new-privileges`. A name such as `nobody` is rejected because scratch has no `/etc/passwd`.

## Features

The feature title matches the filename: underscores become spaces, and the comparison ignores case. `features/later_files.feature` is titled `Later files`.

Scenario titles start with a capital letter.

Do not use `Runtime`, `runtime`, `zoneinfo`, or `setuid` in a feature description or a scenario title. The language job flags those words. They may appear inside a docstring, including help text and expected output.

A step near 100 characters needs `@disableTooLongStep`. A `<` inside a docstring needs `@disableUnknownVariable`.

Leave the Spring Boot parent in `features/java.feature` unchanged unless Maven Central returns 404 for that version.

## Releases

Do not move an existing tag. Release tags and image tags share one number and have no leading `v`. `:latest` tracks the newest release.

A multi-arch image needs a docker-container builder. The default Docker driver cannot publish `linux/amd64` and `linux/arm64` together.

Do not commit `build/`, `dist/`, or `.venv`.

Do not implement a commented TODO unless the task asks for it. That includes `shlex` on the older steps in `features/steps/docker.py`.
