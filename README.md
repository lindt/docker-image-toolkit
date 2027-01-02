# Docker Image Toolkit

[![ci](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml/badge.svg)](https://github.com/lindt/docker-image-toolkit/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/lindt/docker-image-toolkit)](https://github.com/lindt/docker-image-toolkit/releases/latest)
[![license](https://img.shields.io/github/license/lindt/docker-image-toolkit)](LICENSE)
[![image](https://img.shields.io/badge/ghcr.io-lindt%2Fdocker--image--toolkit-2496ED?logo=docker&logoColor=white)](https://github.com/lindt/docker-image-toolkit/pkgs/container/docker-image-toolkit)
[![platforms](https://img.shields.io/badge/platforms-linux%2Famd64%20%7C%20linux%2Farm64-blue)](#publish-linuxamd64-and-linuxarm64)

![Docker Image Toolkit: ship what you actually use. Trace, export, and rebuild a minimal image.](docs/overview.jpg)

Run a command, keep the files that command opens, and write those files onto `scratch`. The result is an image of that program. The package manager, the compiler, and the utilities the run never executed stay behind.

The published toolkit is [`ghcr.io/lindt/docker-image-toolkit:0.5.0`](https://github.com/lindt/docker-image-toolkit/pkgs/container/docker-image-toolkit). `:latest` tracks that release. It is a manifest list, so a build pulls the `linux/amd64` or `linux/arm64` binary that matches the image. Static binaries for both architectures are also on the [release](https://github.com/lindt/docker-image-toolkit/releases/latest).

## Run it once

`--from` is the image that already contains the program. `--tag` is the name of the scratch image to write. The command goes after `--`. Pass the program by its full path: scratch has no `PATH` search, so `ENTRYPOINT` is the first argument exactly as you wrote it.

```bash
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
  ghcr.io/lindt/docker-image-toolkit:0.5.0 \
  apply --tag my-program:min --from ubuntu:24.04 --user 65534:65534 -- /usr/bin/my-program

docker run --rm --user 65534:65534 --cap-drop=ALL --security-opt no-new-privileges my-program:min
```

The socket lets `apply` ask Docker to build. Podman, nerdctl, and Buildah work the same way when their CLI is on `PATH` or their socket is mounted. Tracing itself does not talk to a daemon: the toolkit is a static Linux binary and watches the command with `ptrace`.

Run the command the way production will run it. A path this run never opens stays out of the image. When the image is written, the toolkit prints the `docker run` command, with a tmpfs mount for each volume. `--user 65534:65534` makes that image start as that user. The printed command then includes `--user`, `--cap-drop=ALL`, and `--security-opt no-new-privileges`. Omit `--user` and the image still starts as root.

## What one run keeps

| Start | After one real run |
| --- | --- |
| Official `nginx:1.27` on linux/arm64: **198 MB, 5,150 files** | **12.2 MB, 61 files.** `curl` still returns `Welcome to nginx!` |
| Alpine 3.25 that only runs `echo`: **375 files, about 8.5 MB** (8.3 MB on amd64) | **4 files, about 1.6 MB** (1.4 MB on amd64): BusyBox, `echo`, the shell, and musl |

The Alpine counts ignore `/etc`, `/proc`, `/sys`, `/dev`, and directories. The nginx numbers are the [worked example](examples/nginx/README.md).

## Which files are copied

A file is copied when any of these is true:

- The traced process executes it, or opens it for reading.
- You name it with `--binary` (the program and the libraries it links) or `--config` (a file or directory, copied as it is).
- You pass `--runtime`, and the image has them: the certificate store, the zoneinfo tree, `/etc/localtime`, `/etc/hosts`, `/etc/resolv.conf`, `/etc/nsswitch.conf`, and the name-lookup libraries `libnss_dns`, `libnss_files`, and `libresolv`.

A file opened only for writing is left out. A file opened for reading and writing under `/tmp`, `/var/tmp`, `/run`, `/var/run`, `/var/log`, or `/var/cache` is left out the same way. Its directory is recorded as a volume. `apply --tag` puts that volume on the image and prints the mount in the run command. The [nginx example](examples/nginx/README.md) needs those mounts for its cache, logs, and pid file. A read-write file anywhere else, such as a database under `/app`, is copied.

A server that stays running needs `--probe`. The probe is a shell command, retried until it exits 0. The files that successful request opens are kept.

```bash
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
  ghcr.io/lindt/docker-image-toolkit:0.5.0 \
  apply --tag nginx-min --from nginx:1.27 --runtime \
  --probe 'curl --fail --silent http://127.0.0.1/' \
  -- /docker-entrypoint.sh nginx -g 'daemon off;'
```

One trace is one run. `apply` then prints the certificates, zoneinfo, locales, and templates that were left out. A later request that opens a file this run never touched will not find it. For nginx, that includes `50x.html` and the dynamic modules. Name those with `--config` or `--binary`, or make the probe open them. The nginx notes list each one.

## Less for an intruder to use

A break-in can use only what the image contains. Package managers, compilers, and unused utilities are absent, so they cannot become a foothold. The program is still there, and so is any shell or helper it actually executed. The nginx entrypoint keeps `sh`, `awk`, `find`, `grep`, and `sed` because the trace saw them run. `scan` names the leftovers that are still risky: setuid and setgid binaries, world-writable paths, private keys, and unlocked accounts.

Copied files are mode `0644` or `0755`, so a user other than root can read them. `--user` writes `USER` and `COPY --chown` into the scratch image. A name such as `nobody` does not work: scratch has no `/etc/passwd`, so pass a numeric id. A port below 1024 still needs a higher port, or `--cap-add NET_BIND_SERVICE` on the printed run command. A setuid or setgid bit kept by `--config` is named, because that file can change user when the run command's restrictions are removed.

## Inside a Dockerfile

Use this when the program is installed in an earlier stage. Name that stage `development`. `apply` without `--tag` copies the files to `--path` and prints the scratch stage. The second stage is that result.

```Dockerfile
FROM ubuntu:24.04 AS development

RUN apt-get update \
 && apt-get install -y --no-install-recommends my-program \
 && rm -rf /var/lib/apt/lists/*

COPY --from=ghcr.io/lindt/docker-image-toolkit:0.5.0 /docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit apply --path=/export --user 65534:65534 -- /usr/bin/my-program
RUN /docker-image-toolkit validate --path=/export -- /usr/bin/my-program

FROM scratch
COPY --chown=65534:65534 --from=development /export /
ENTRYPOINT ["/usr/bin/my-program"]
USER 65534:65534
```

`validate` prints every copied file, then certificates, zoneinfo, locales, and templates that were left out, then runs the program inside the result.

The same Dockerfile builds with Docker, Podman, Buildah, and nerdctl. The build has to be allowed to trace its own child, on the architecture of the image. A seccomp profile or a cluster policy that blocks `ptrace` stops the trace.

The smallest example is [`examples/echo`](examples/echo/Dockerfile): Alpine `echo`, four files, scratch.

```bash
docker build -f examples/echo/Dockerfile -t hello-min examples/echo
docker run --rm hello-min hello
```

## Check the result

| Command | What you learn |
| --- | --- |
| `validate --path /export -- /usr/bin/my-program` | Every copied file, the usual paths that were left out, then the program running inside the result. |
| `inspect --within /app -- /start.sh` | Directories the command never touched. A directory is one line when every file under it was unused. |
| `unused --within /app -- /start.sh` | Every unused file under one directory. |
| `scan --path /export` | setuid and setgid binaries, world-writable paths, private keys, and unlocked `/etc/shadow` accounts. |

`/tmp`, `/var/tmp`, `/run`, `/var/run`, `/dev`, `/proc`, and `/sys` are how a container runs, so `scan` of `/` does not flag them.

## Commands

| Command | What it does |
| --- | --- |
| `apply --tag my-program:min --from ubuntu:24.04 -- /usr/bin/my-program` | Write a scratch image of that command. |
| `export --path /export -- /usr/bin/my-program` | Copy the files into `--path` and print `volumes:`. |
| `validate --path /export -- /usr/bin/my-program` | Show what was copied and left out, then run the command. |
| `inspect --within /app -- /start.sh` | List unused directories. |
| `unused --within /app -- /start.sh` | List every unused file under one directory. |
| `scan --path /export` | Report risky files in a tree. |

`docker-image-toolkit <command> --help` prints the same flags.

## Flags

`export` and `apply` share `--path`, `--binary`, `--config`, `--probe`, `--runtime`, and `--verbose`. Repeat `--binary` and `--config` for each path. `--from`, `--tag`, and `--user` belong to `apply`.

| Flag | Meaning |
| --- | --- |
| `--from` | Image that contains the command. Required with `--tag`. |
| `--tag` | Name of the scratch image to write. Required with `--from`. |
| `--path` | Directory that receives the files. Default: `/export`. |
| `-b`, `--binary` | Executable to copy with its libraries. |
| `-c`, `--config` | File or directory to copy unchanged. |
| `--probe` | Shell command to run while tracing. Retried until it exits 0. |
| `--runtime` | Also copy certificates, zoneinfo, and name lookup files. |
| `--verbose` | Log every file as it is copied. |
| `--user` | `apply` only. Numeric user for the scratch image, for example `65534:65534`. |

Libraries loaded with `dlopen` are included, because the trace sees the open.

## Publish linux/amd64 and linux/arm64

`ptrace` works when the toolkit and the image are the same architecture. Build the amd64 image on an amd64 machine and the arm64 image on an arm64 machine, then publish one manifest list. [`examples/multiarch/Dockerfile`](examples/multiarch/Dockerfile) copies the published toolkit and traces inside that stage. [`examples/multiarch/github-actions.yml`](examples/multiarch/github-actions.yml) runs the build on `ubuntu-24.04` and `ubuntu-24.04-arm`, then joins the two digests.

On one machine, build the architecture that machine is:

```bash
docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
```

If the binary and the image disagree, or the stage is running under QEMU or Rosetta, the toolkit exits and names the native runner to use.

## Work on the toolkit

Go 1.24. `bin/build_elf` writes a static Linux binary at `build/docker-image-toolkit` for the machine you run it on. That binary has to match the stage that runs it.

```bash
bin/unittest
bin/test_specification
```

`bin/unittest` runs the Go tests. `bin/test_specification` runs the feature specifications. Both expect Docker.

[GNU General Public License v3.0](LICENSE).

## Related work

- [container-hardening](https://github.com/thomasfricke/container-hardening/blob/main/harden)
- [distroless](https://github.com/GoogleContainerTools/distroless)
- [docker-slim](https://github.com/docker-slim/docker-slim)
- [Docker with strace](https://stenci.la/blog/2017-07-docker-with-strace/)
