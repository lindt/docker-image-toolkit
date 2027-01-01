# syntax=docker/dockerfile:1
#
# Build this on a runner of the target architecture.
# An emulated stage starts the toolkit and ptrace then hangs or lies.
# The toolkit itself is copied from ghcr.io/lindt/docker-image-toolkit:0.4.0.
#
#   docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
#   docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
FROM alpine:3.25 AS development

COPY --from=ghcr.io/lindt/docker-image-toolkit:0.4.0 /docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit export --path=/export -- echo hello
RUN /docker-image-toolkit validate --path=/export -- /bin/echo hello

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
