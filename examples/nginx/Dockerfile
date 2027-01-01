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
ARG TOOLKIT_VERSION=0.2.0
ADD https://github.com/lindt/docker-image-toolkit/releases/download/${TOOLKIT_VERSION}/docker-image-toolkit-${TOOLKIT_VERSION}-linux-${TARGETARCH} /docker-image-toolkit
RUN chmod +x /docker-image-toolkit \
 && case "$TARGETARCH" in \
      amd64) echo "6ee261c021ffa70bad309b9a317636fc1704dc28b643f2bd77e09f91c96bc94f  /docker-image-toolkit" ;; \
      arm64) echo "49de0cbc50e27328f5ab06590ead87d685316c1524568fe7fad2132ea1e23c65  /docker-image-toolkit" ;; \
      *) echo "no release binary for linux/$TARGETARCH" >&2; exit 1 ;; \
    esac | sha256sum -c -
RUN /docker-image-toolkit export --path=/export \
  --probe 'i=0; while [ "$i" -lt 100 ]; do curl --fail --silent http://127.0.0.1/ && exit 0; i=$((i+1)); sleep 0.1; done; exit 1' \
  -- /docker-entrypoint.sh nginx -g 'daemon off;'

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["nginx", "-g", "daemon off;"]
