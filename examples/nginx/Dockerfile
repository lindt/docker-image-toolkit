# Official nginx, reduced to the welcome-page request plus certificates,
# zoneinfo, and name lookup.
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

COPY --from=ghcr.io/lindt/docker-image-toolkit:0.5.0 /docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit export --path=/export \
  --runtime \
  --probe 'curl --fail --silent http://127.0.0.1/' \
  -- /docker-entrypoint.sh nginx -g 'daemon off;'

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["nginx", "-g", "daemon off;"]
