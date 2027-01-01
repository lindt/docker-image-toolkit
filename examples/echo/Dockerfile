# Smallest working image. Downloads release 0.2.0 for this architecture.
#
#   docker build -f examples/echo/Dockerfile -t hello-min examples/echo
#   docker run --rm hello-min hello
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

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
