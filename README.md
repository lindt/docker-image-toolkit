# Docker Image Toolkit

[![ci](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml/badge.svg)](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml)

**Ship the program. Leave the distribution behind.**

A base image is a whole Linux userspace so that one command can run. This toolkit runs that command, watches the files it opens, and copies those files onto `scratch`. The result is an image of your program.

| What you start with | What one real run keeps |
| --- | --- |
| Official `nginx:1.27` on linux/arm64: **198 MB, 5,150 files** | **12.2 MB, 61 files.** `curl` still returns `Welcome to nginx!` |
| Alpine 3.25 that only runs `echo`: **375 files, about 8.5 MB** (8.3 MB on amd64) | **4 files, about 1.6 MB** (1.4 MB on amd64): BusyBox, `echo`, the shell, and musl |

The Alpine counts ignore `/etc`, `/proc`, `/sys`, `/dev`, and directories. The nginx build is [the worked example](examples/nginx/README.md), including what a later request can still need.

## Try it

The example downloads [release 0.3.0](https://github.com/lindt/docker-image-toolkit/releases/tag/0.3.0) for the architecture you build and checks its SHA-256.

```bash
docker build -f examples/echo/Dockerfile -t hello-min examples/echo
docker run --rm hello-min hello
```

`docker run` prints `hello`.

## Put it in front of your program

Download the binary that matches the image. `linux/amd64` and `linux/arm64` are published for 0.3.0. `apply` copies what the command needs and prints the scratch stage in the build log. `validate` runs that command inside the copied tree, so a missing certificate or template fails the build while you can still fix it.

```Dockerfile
FROM ubuntu:24.04 AS development

RUN apt-get update \
 && apt-get install -y --no-install-recommends my-program \
 && rm -rf /var/lib/apt/lists/*

ARG TARGETARCH
ARG TOOLKIT_VERSION=0.3.0
ADD https://github.com/lindt/docker-image-toolkit/releases/download/${TOOLKIT_VERSION}/docker-image-toolkit-${TOOLKIT_VERSION}-linux-${TARGETARCH} /docker-image-toolkit
RUN chmod +x /docker-image-toolkit
RUN /docker-image-toolkit apply --path=/export -- /usr/bin/my-program
RUN /docker-image-toolkit validate --path=/export -- /usr/bin/my-program

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/usr/bin/my-program"]
```

Name that first stage `development`. The scratch stage printed by `apply` copies `/export` from it.

The command goes after `--`. Flags for the toolkit go before it. Run the command the way production will run it. A path this run never touches stays out of the image.

```bash
docker-image-toolkit apply --path /export \
  --binary /bin/sh \
  --config /etc/myapp \
  -- /usr/bin/my-program
```

For a server, `--probe` sends a request while the process is traced. The files that request opens are kept, and the server is stopped when the probe finishes.

```bash
docker-image-toolkit apply --path /export \
  --probe 'curl --fail http://localhost' \
  -- nginx -g 'daemon off;'
```

Files opened only for writing are left out of the image. Their directories are printed as `volumes:`, created under `--path`, and added to the scratch stage as `VOLUME` lines. Mount them when you run the container. The nginx example needs tmpfs for its cache, logs, and pid file, and the build log names those directories.

## Know what you kept

A slim image people trust is one you can explain.

- **`validate`** prints every copied file, then the certificates, zoneinfo, locales, and templates that were left out, then runs your program inside the result.
- **`inspect`** prints the directories a command never touched. A directory appears once when every file under it was unused.
- **`scan`** names setuid and setgid binaries, world-writable paths, private keys, and unlocked `/etc/shadow` accounts in the tree you point it at.

`/tmp` and `/run` are how a container writes at runtime, so `scan` does not flag them.

## Publish linux/amd64 and linux/arm64

`ptrace` works when the toolkit and the image are the same architecture. Build the amd64 image on an amd64 machine and the arm64 image on an arm64 machine, then publish one manifest list. [`examples/multiarch/Dockerfile`](examples/multiarch/Dockerfile) downloads the 0.3.0 binary for `$TARGETARCH` and traces inside that stage. [`examples/multiarch/github-actions.yml`](examples/multiarch/github-actions.yml) runs the build on `ubuntu-24.04` and `ubuntu-24.04-arm`, then joins the two digests.

On one machine, build the architecture that machine is:

```bash
docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
```

If the binary and the image disagree, or the stage is running under QEMU or Rosetta, the toolkit exits and names the native runner to use.

## Commands

| Command | What it does |
| --- | --- |
| `apply -- /usr/bin/my-program` | Copy the files that command needs and print a scratch stage. |
| `export -- /usr/bin/my-program` | Copy those files into `--path` and print `volumes:`. |
| `validate -- /usr/bin/my-program` | Show what was copied and left out, then run the command inside `--path`. |
| `inspect --within /app -- /start.sh` | List unused files. A fully unused directory is one line. |
| `unused --within /app -- /start.sh` | List every unused file under one directory. |
| `scan --path /` | Report setuid binaries, world-writable paths, private keys, and unlocked accounts. |

`export` and `apply` share these flags:

| Flag | Meaning |
| --- | --- |
| `--path` | Directory that receives the minimized filesystem. Default: `/export`. |
| `-b`, `--binary` | Executable to copy with its libraries. Repeat for each program. |
| `-c`, `--config` | File or directory to copy unchanged. Repeat for each path. |
| `--probe` | Shell command to run while tracing, for servers. |
| `--verbose` | Log every file as it is copied. |

A file is copied when the traced process executes it or opens it for reading, or when `--binary` or `--config` names it. Libraries loaded with `dlopen` are included, because the trace sees the open. Libraries that appear only in `ldd` of a binary you never run are not. `docker-image-toolkit <command> --help` prints the same flags.

## Requirements

Docker, for using the release binary.

Go 1.24, for working on the toolkit. `bin/build_elf` writes a static Linux binary at `build/docker-image-toolkit` for the machine you run it on. That binary has to match the stage that runs it.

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
