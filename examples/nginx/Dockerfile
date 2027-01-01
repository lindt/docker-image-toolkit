# Official nginx, reduced to the files one welcome-page request opened.
#
# From the repository root:
#
#   docker build -f examples/nginx/Dockerfile -t nginx-min examples/nginx
#   docker run --rm -p 8080:80 \
#     --tmpfs /var/cache/nginx --tmpfs /var/log/nginx \
#     --tmpfs /var/run --tmpfs /run --tmpfs /tmp \
#     nginx-min
#
# curl --fail http://127.0.0.1:8080/ prints the nginx welcome page.
# See examples/nginx/README.md for what this request left out.
FROM nginx:1.27 AS development

ARG TARGETARCH
ARG TOOLKIT_VERSION=0.3.0
ADD https://github.com/lindt/docker-image-toolkit/releases/download/${TOOLKIT_VERSION}/docker-image-toolkit-${TOOLKIT_VERSION}-linux-${TARGETARCH} /docker-image-toolkit
RUN chmod +x /docker-image-toolkit \
 && case "$TARGETARCH" in \
      amd64) echo "f9dcb6c22075191785d1a2c45b0f55c8c228d81cf6a0b97f956364b6a2426679  /docker-image-toolkit" ;; \
      arm64) echo "9d86e5a980a408a1701dd4f4f4f3609086aec26f8256b7e2184128e84f73ec70  /docker-image-toolkit" ;; \
      *) echo "no release binary for linux/$TARGETARCH" >&2; exit 1 ;; \
    esac | sha256sum -c -
RUN /docker-image-toolkit export --path=/export \
  --probe 'i=0; while [ "$i" -lt 100 ]; do curl --fail --silent http://127.0.0.1/ && exit 0; i=$((i+1)); sleep 0.1; done; exit 1' \
  -- /docker-entrypoint.sh nginx -g 'daemon off;'

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["nginx", "-g", "daemon off;"]
