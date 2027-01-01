# Docker Image Toolkit

[![ci](https://github.com/manitaro/docker-image-toolkit/actions/workflows/ci.yml/badge.svg)](https://github.com/manitaro/docker-image-toolkit/actions/workflows/ci.yml)

Build a container image from the files one command actually uses.

`export` runs that command, follows the programs it executes, and copies the binaries, libraries, and opened files into a directory. The next stage copies the directory onto `scratch`. The resulting image carries the application instead of a full distribution.

## Requirements

- Docker
- Go 1.24, to build the toolkit

`bin/build_elf` writes a static Linux binary at `build/docker-image-toolkit` for the architecture of the machine you run it on. The trace uses `ptrace`, so that binary has to match the image stage that runs it.

## Quick start

From the repository root:

```bash
bin/build_elf
docker build -f examples/echo/Dockerfile -t hello-min .
docker run --rm hello-min hello
```

The image contains `echo`, its dynamic linker, and nothing else. `docker run` prints `hello`.

## Use it in your image

Build the toolkit, then copy `build/docker-image-toolkit` into the context of your Dockerfile.

```Dockerfile
FROM ubuntu:24.04 AS development

RUN apt-get update \
 && apt-get install -y --no-install-recommends my-program \
 && rm -rf /var/lib/apt/lists/*

COPY docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit export --path=/export -- /usr/bin/my-program

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/usr/bin/my-program"]
```

Place the command after `--`. Everything before `--` is a flag for the toolkit.

```bash
docker-image-toolkit export --path /export \
  --binary /bin/sh \
  --config /etc/myapp \
  -- /usr/bin/my-program
```

## Export

```text
docker-image-toolkit export [flags] -- command [arguments]
```

| Flag | Meaning |
| --- | --- |
| `--path` | Directory that receives the minimized filesystem. Default: `/export`. |
| `-b`, `--binary` | Executable to copy together with its libraries. Repeat for each program. |
| `-c`, `--config` | File or directory to copy unchanged. Repeat for each path. |
| `--probe` | Shell command to run while the process is traced. Use this for a server: one request makes it open the files a real call needs. |
| `--verbose` | Print each file as it is copied. |

`docker-image-toolkit export --help` prints the same flags.

A file is included when the traced process executes it or opens it, or when `--binary` or `--config` names it. A path this run never touches stays out of the directory. Run the command so that it exercises the paths the final image must contain.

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
