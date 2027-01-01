# nginx

The official [`nginx:1.27`](https://hub.docker.com/_/nginx) image is the usual public demo for shrinking a container: start it, request `/`, and keep only the files that request opened. On linux/arm64, nginx 1.27.5 went from **198 MB and 5,150 files** to **12.2 MB and 61 files**. `curl` still returned `Welcome to nginx!`.

## Build and run

The Dockerfile downloads [release 0.3.0](https://github.com/lindt/docker-image-toolkit/releases/tag/0.3.0) for the architecture of the build and checks its SHA-256.

```bash
docker build -f examples/nginx/Dockerfile -t nginx-min examples/nginx
docker run --rm -p 8080:80 \
  --tmpfs /var/cache/nginx \
  --tmpfs /var/log/nginx \
  --tmpfs /var/run \
  --tmpfs /run \
  --tmpfs /tmp \
  nginx-min
```

The scratch image has no writable directories. nginx and its entrypoint need those tmpfs mounts for the cache, logs, and pid file. Export prints directories that were only written under `volumes:`. Then:

```bash
curl --fail http://127.0.0.1:8080/
```

The Dockerfile traces `/docker-entrypoint.sh nginx -g 'daemon off;'` and, while that process is running, curls `http://127.0.0.1/` until the welcome page comes back. That is the same command the upstream image runs.

## What one request kept

nginx, `index.html`, `mime.types`, `nginx.conf`, `conf.d/default.conf`, the entrypoint scripts under `/docker-entrypoint.d`, the shell, and the libraries those programs loaded: `libc`, `libssl`, `libcrypto`, `libpcre2`, and `libz`. The entrypoint also opened `awk`, `find`, `grep`, and `sed`.

## What a later request can still need

These paths exist in `nginx:1.27` and were not opened. A config or a request that needs them fails until you pass them to `export`.

| Left out | Loaded when |
| --- | --- |
| Dynamic modules in `/usr/lib/nginx/modules`: `ngx_http_js`, `ngx_http_image_filter`, `ngx_http_xslt_filter`, `ngx_http_geoip`, `ngx_stream_js`, `ngx_stream_geoip` | A config uses `load_module`. Their libraries are gone as well: `libgd`, `libxml2`, `libxslt`, and `njs`. |
| `/usr/share/nginx/html/50x.html` | Any response other than the welcome page. `/` was the only HTML file opened. |
| `/etc/nginx/fastcgi_params`, `scgi_params`, `uwsgi_params` | A `location` includes them. |
| `/etc/ssl/certs/ca-certificates.crt` and the rest of the certificate store | `proxy_pass https://…` or any TLS check. `libssl` is already in the image because nginx is linked to it. The trust store was never read. |
| `libnss_dns.so.2`, `libnss_files.so.2`, `libresolv.so.2` | The first glibc hostname lookup. The probe called `127.0.0.1`, so glibc never `dlopen`ed them. |
| `/usr/share/zoneinfo` (1,265 files) | A timezone other than the build default. `/etc/localtime` is still a symlink to `zoneinfo/Etc/UTC`, and that file was not copied. |
| `/usr/lib/locale/C.utf8` | A locale-sensitive path. |
| `/usr/bin/envsubst` | A template under `/etc/nginx/templates`. The script `20-envsubst-on-templates.sh` was copied. This image ships no templates, so `envsubst` never ran. |
| OpenSSL `ossl-modules/legacy.so` | An old cipher or digest. |

The rest of the 5,112 removed files are the Debian userland this request never touches: apt and dpkg metadata, documentation, and extra programs. `curl` is one of them. It was only the probe, so it is not part of the server image.

Put a path back by naming it on `export`. `--config` copies a file or directory. `--binary` copies a program together with its libraries.

```bash
/docker-image-toolkit export --path=/export \
  --config /usr/share/nginx/html/50x.html \
  --config /etc/ssl/certs/ca-certificates.crt \
  --config /etc/nginx/fastcgi_params \
  --config /usr/lib/aarch64-linux-gnu/libnss_dns.so.2 \
  --binary /usr/bin/envsubst \
  --probe 'i=0; while [ "$i" -lt 100 ]; do curl --fail --silent http://127.0.0.1/ && exit 0; i=$((i+1)); sleep 0.1; done; exit 1' \
  -- /docker-entrypoint.sh nginx -g 'daemon off;'
```

The NSS library path is `lib/aarch64-linux-gnu` on arm64 and `lib/x86_64-linux-gnu` on amd64. Pass the directory `/usr/lib/nginx/modules` with `--config` when the config loads a dynamic module, and pass the module's own libraries the same way.
