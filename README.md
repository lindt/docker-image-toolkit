# Docker Image Toolkit

[![ci](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml/badge.svg)](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/lindt/docker-image-toolkit)](https://github.com/lindt/docker-image-toolkit/releases/latest)
[![license](https://img.shields.io/github/license/lindt/docker-image-toolkit)](LICENSE)
[![image](https://img.shields.io/badge/ghcr.io-lindt%2Fdocker--image--toolkit-2496ED?logo=docker&logoColor=white)](https://github.com/lindt/docker-image-toolkit/pkgs/container/docker-image-toolkit)
[![platforms](https://img.shields.io/badge/platforms-linux%2Famd64%20%7C%20linux%2Farm64-blue)](#publish-linuxamd64-and-linuxarm64)

![Docker Image Toolkit: ship what you actually use. Trace, export, and rebuild a minimal image.](docs/overview.jpg)

**Ship the program. Leave the distribution behind.**

A base image is a whole Linux userspace so that one command can run. This toolkit runs that command, watches the files it opens, and copies those files onto `scratch`. The result is an image of your program.

| What you start with | What one real run keeps |
| --- | --- |
| Official `nginx:1.27` on linux/arm64: **198 MB, 5,150 files** | **12.2 MB, 61 files.** `curl` still returns `Welcome to nginx!` |
| Alpine 3.25 that only runs `echo`: **375 files, about 8.5 MB** (8.3 MB on amd64) | **4 files, about 1.6 MB** (1.4 MB on amd64): BusyBox, `echo`, the shell, and musl |

The Alpine counts ignore `/etc`, `/proc`, `/sys`, `/dev`, and directories. The nginx build is [the worked example](examples/nginx/README.md), including what a later request can still need.

## Less for an intruder to use

Someone who gets into the container can run whatever the image still contains. A normal base image contains a package manager, a compiler, extra shells, and a pile of utilities the program never executed. Those are the tools a break-in turns into a foothold.

This image ships the files the traced run opened. Anything this run did not need is absent, so it cannot be misused. The program itself is still there, and so is a shell or helper that the program actually executed. `scan` names the risky leftovers: setuid and setgid binaries, world-writable paths, private keys, and unlocked accounts.

## Try it

The example copies the toolkit from [`ghcr.io/lindt/docker-image-toolkit:0.4.0`](https://github.com/lindt/docker-image-toolkit/pkgs/container/docker-image-toolkit). That image is a manifest list: the build takes the binary that matches its architecture.

```bash
docker build -f examples/echo/Dockerfile -t hello-min examples/echo
docker run --rm hello-min hello
```

`docker run` prints `hello`.

The same Dockerfile builds with Podman, Buildah, and nerdctl. Tracing does not talk to a daemon. The toolkit is a static Linux binary: it watches the command with `ptrace` and copies the files that command opens. `apply --from` and `--tag` then ask Docker, Podman, nerdctl, or Buildah to write the scratch image.

```bash
podman build -f examples/echo/Dockerfile -t hello-min examples/echo
buildah bud -f examples/echo/Dockerfile -t hello-min examples/echo
nerdctl build -f examples/echo/Dockerfile -t hello-min examples/echo
```

The build has to be allowed to trace its own child, on the architecture of the image. A seccomp profile or a cluster policy that blocks `ptrace` stops the trace.

## Put it in front of your program

One command writes the image. `--from` is the image that contains the program. `--tag` is the name to give the scratch image. Mount the builder socket so apply can build.

```bash
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
  ghcr.io/lindt/docker-image-toolkit:0.4.0 \
  apply --tag my-program:min --from ubuntu:24.04 -- /usr/bin/my-program
docker run --rm my-program:min
```

`linux/amd64` and `linux/arm64` are both in that image, and `:latest` tracks the 0.4.0 release. The command goes after `--`. Flags for the toolkit go before it. Run the command the way production will run it. A path this run never touches stays out of the image.

A Dockerfile can do the same job when the program is installed in an earlier stage. Name that stage `development`. Without `--tag`, apply copies the files and prints the scratch stage, which is the second stage below.

```Dockerfile
FROM ubuntu:24.04 AS development

RUN apt-get update \
 && apt-get install -y --no-install-recommends my-program \
 && rm -rf /var/lib/apt/lists/*

COPY --from=ghcr.io/lindt/docker-image-toolkit:0.4.0 /docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit apply --path=/export -- /usr/bin/my-program
RUN /docker-image-toolkit validate --path=/export -- /usr/bin/my-program

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/usr/bin/my-program"]
```

```bash
docker-image-toolkit apply --path /export \
  --binary /bin/sh \
  --config /etc/myapp \
  -- /usr/bin/my-program
```

For a server, `--probe` sends a request while the process is traced and retries it until the command exits 0. The files that successful request opens are kept. `--runtime` also copies the certificate store, zoneinfo, and the libraries a later name lookup opens, when the image has them.

```bash
docker-image-toolkit apply --path /export \
  --runtime \
  --probe 'curl --fail http://127.0.0.1/' \
  -- nginx -g 'daemon off;'
```

Files opened only for writing are left out of the image. Their directories become volumes on the image apply writes, and on the printed scratch stage when you omit `--tag`. Mount them when you run the container. The nginx example needs tmpfs for its cache, logs, and pid file.

## Know what you kept

A slim image people trust is one you can explain.

- **`validate`** prints every copied file, then the certificates, zoneinfo, locales, and templates that were left out, then runs your program inside the result.
- **`inspect`** prints the directories a command never touched. A directory appears once when every file under it was unused.
- **`scan`** names setuid and setgid binaries, world-writable paths, private keys, and unlocked `/etc/shadow` accounts in the tree you point it at.

`/tmp` and `/run` are how a container writes at runtime, so `scan` does not flag them.

## Publish linux/amd64 and linux/arm64

`ptrace` works when the toolkit and the image are the same architecture. Build the amd64 image on an amd64 machine and the arm64 image on an arm64 machine, then publish one manifest list. [`examples/multiarch/Dockerfile`](examples/multiarch/Dockerfile) copies `ghcr.io/lindt/docker-image-toolkit:0.4.0` and traces inside that stage. [`examples/multiarch/github-actions.yml`](examples/multiarch/github-actions.yml) runs the build on `ubuntu-24.04` and `ubuntu-24.04-arm`, then joins the two digests.

On one machine, build the architecture that machine is:

```bash
docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
```

If the binary and the image disagree, or the stage is running under QEMU or Rosetta, the toolkit exits and names the native runner to use.

## Commands

| Command | What it does |
| --- | --- |
| `apply --tag my-program:min --from ubuntu:24.04 -- /usr/bin/my-program` | Write a scratch image of that command. |
| `export -- /usr/bin/my-program` | Copy those files into `--path` and print `volumes:`. |
| `validate -- /usr/bin/my-program` | Show what was copied and left out, then run the command inside `--path`. |
| `inspect --within /app -- /start.sh` | List unused files. A fully unused directory is one line. |
| `unused --within /app -- /start.sh` | List every unused file under one directory. |
| `scan --path /` | Report setuid binaries, world-writable paths, private keys, and unlocked accounts. |

`export` and `apply` share these flags:

| Flag | Meaning |
| --- | --- |
| `--from` | Image that contains the command. Use with `--tag`. |
| `--tag` | Name of the scratch image to write. |
| `--path` | Directory that receives the minimized filesystem. Default: `/export`. |
| `-b`, `--binary` | Executable to copy with its libraries. Repeat for each program. |
| `-c`, `--config` | File or directory to copy unchanged. Repeat for each path. |
| `--probe` | Shell command to run while tracing. Retried until it exits 0. |
| `--runtime` | Also copy certificates, zoneinfo, and name lookup files. |
| `--verbose` | Log every file as it is copied. |

A file is copied when the traced process executes it or opens it for reading, or when `--binary`, `--config`, or `--runtime` names it. `--runtime` adds the certificate store, zoneinfo, and the name-lookup libraries. Libraries loaded with `dlopen` are included, because the trace sees the open. `docker-image-toolkit <command> --help` prints the same flags.

## Requirements

A builder that runs a Dockerfile on the image's own architecture: Docker, Podman, Buildah, or nerdctl. `apply --tag` needs that builder on `PATH`, or its socket mounted at `/var/run/docker.sock`.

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
