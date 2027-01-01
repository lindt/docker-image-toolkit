# syntax=docker/dockerfile:1
#
# Build this on a runner of the target architecture.
# An emulated stage starts the toolkit and ptrace then hangs or lies.
# The toolkit itself comes from release 0.2.0 for $TARGETARCH.
#
#   docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
#   docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
FROM alpine:3.25 AS development

ARG TARGETARCH
ARG TOOLKIT_VERSION=0.2.0
ADD https://github.com/lindt/docker-image-toolkit/releases/download/${TOOLKIT_VERSION}/docker-image-toolkit-${TOOLKIT_VERSION}-linux-${TARGETARCH} /docker-image-toolkit
RUN chmod +x /docker-image-toolkit \
 && case "$TARGETARCH" in \
      amd64) echo "6ee261c021ffa70bad309b9a317636fc1704dc28b643f2bd77e09f91c96bc94f  /docker-image-toolkit" ;; \
      arm64) echo "49de0cbc50e27328f5ab06590ead87d685316c1524568fe7fad2132ea1e23c65  /docker-image-toolkit" ;; \
      *) echo "no release binary for linux/$TARGETARCH" >&2; exit 1 ;; \
    esac | sha256sum -c -
RUN /docker-image-toolkit export --path=/export -- echo hello
RUN /docker-image-toolkit validate --path=/export -- /bin/echo hello

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
