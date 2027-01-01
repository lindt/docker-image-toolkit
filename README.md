# Docker Image Toolkit

[![ci](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml/badge.svg)](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml)

Ship the program, not the distribution.

A base image carries a whole userspace so that one command can run. This toolkit runs that command under `ptrace` and copies the binaries, libraries, and files it actually opens. The next stage puts that directory on `scratch`. What remains is the application.

On Alpine 3.25, an image that only runs `echo` is **375 files and about 8.5 MB** (8.3 MB on amd64). Tracing `echo` and keeping `/bin/sh` leaves **4 files and about 1.6 MB** (1.4 MB on amd64): the `echo` applet, BusyBox, the shell, and musl. Those counts ignore `/etc`, `/proc`, `/sys`, `/dev`, and directories.

## Quick start

From the repository root:

```bash
bin/build_elf
docker build -f examples/echo/Dockerfile -t hello-min .
docker run --rm hello-min hello
```

`docker run` prints `hello`.

## Publish linux/amd64 and linux/arm64

`ptrace` works only when the toolkit runs on the same architecture as the stage. Build the amd64 image on an amd64 runner and the arm64 image on an arm64 runner, then publish one manifest list. A single `docker buildx build --platform linux/amd64,linux/arm64` emulates the foreign stage: the binary starts, and the trace hangs or copies the wrong files. The toolkit exits instead and names the runners to use.

[`examples/multiarch/Dockerfile`](examples/multiarch/Dockerfile) compiles the toolkit for `$TARGETARCH` on the builder, then traces inside the target stage. [`examples/multiarch/github-actions.yml`](examples/multiarch/github-actions.yml) runs that file on `ubuntu-24.04` and `ubuntu-24.04-arm` and joins the two digests.

On each machine the build is one platform:

```bash
docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
```

## Use it in an image

Build the toolkit, then copy `build/docker-image-toolkit` into the image you want to shrink.

```Dockerfile
FROM ubuntu:24.04 AS development

RUN apt-get update \
 && apt-get install -y --no-install-recommends my-program \
 && rm -rf /var/lib/apt/lists/*

COPY docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit export --path=/export -- /usr/bin/my-program
RUN /docker-image-toolkit validate --path=/export -- /usr/bin/my-program

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/usr/bin/my-program"]
```

The command goes after `--`. Flags for the toolkit go before it.

```bash
docker-image-toolkit export --path /export \
  --binary /bin/sh \
  --config /etc/myapp \
  -- /usr/bin/my-program
```

Run the command the way production will run it. A path this run never touches stays out of the image. For a server, `--probe` runs a request while the process is traced, so the files that request opens are included, and the server is stopped when the probe finishes.

```bash
docker-image-toolkit export --path /export \
  --probe 'curl --fail http://localhost' \
  -- nginx -g 'daemon off;'
```

## Commands

### export

```text
docker-image-toolkit export [flags] -- command [arguments]
```

| Flag | Meaning |
| --- | --- |
| `--path` | Directory that receives the minimized filesystem. Default: `/export`. |
| `-b`, `--binary` | Executable to copy with its libraries. Repeat for each program. |
| `-c`, `--config` | File or directory to copy unchanged. Repeat for each path. |
| `--probe` | Shell command to run while tracing, for servers. |
| `--verbose` | Log every file as it is copied. |

`docker-image-toolkit export --help` prints the same flags.

A file is copied when the traced process executes it or opens it, or when `--binary` or `--config` names it. Shared libraries that are loaded with `dlopen` are included, because the trace sees the open. Libraries that only show up in `ldd` of a binary you never run are not.

### unused

```text
docker-image-toolkit unused --within /app -- /start.sh
```

Runs the command and prints files under `--within` that it did not open. The command's own output is printed first.

### validate

```text
docker-image-toolkit validate --path /export -- /usr/bin/my-program
```

Prints every file in `--path`, then the certificates, zoneinfo, locales, and templates that exist on the system and were not copied. It then runs the command inside `--path`. That directory is what the scratch image contains, so a command that exits 0 is the probe the build keeps. The build fails when the probe does not, and the error tells you to pass `--config` on export for a path the next request needs.

`unused` still answers "what under this one directory was never opened". `validate` answers the report you keep: these paths were copied, these were not, and this probe passed.

## Requirements

- Docker
- Go 1.24, to build the toolkit

`bin/build_elf` writes a static Linux binary at `build/docker-image-toolkit` for the architecture of the machine you run it on. That binary has to match the stage that runs it. Publishing both architectures is described above.

## Development

```bash
bin/unittest
bin/test_specification
```

`bin/unittest` runs the Go tests. `bin/test_specification` runs the feature specifications. Both expect Docker.

## License

[GNU General Public License v3.0](LICENSE).

## Related work

- [container-hardening](https://github.com/thomasfricke/container-hardening/blob/main/harden)
- [distroless](https://github.com/GoogleContainerTools/distroless)
- [docker-slim](https://github.com/docker-slim/docker-slim)
- [Docker with strace](https://stenci.la/blog/2017-07-docker-with-strace/)
