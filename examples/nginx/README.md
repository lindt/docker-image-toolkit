# nginx

The official [`nginx:1.27`](https://hub.docker.com/_/nginx) image is the usual public demo for shrinking a container: start it, request `/`, and keep only the files that request opened. On linux/arm64, nginx 1.27.5 went from **198 MB and 5,150 files** to **12.2 MB and 61 files**. `curl` still returned `Welcome to nginx!`.

## Build and run

The Dockerfile copies the toolkit from [`ghcr.io/lindt/docker-image-toolkit:0.5.0`](https://github.com/lindt/docker-image-toolkit/pkgs/container/docker-image-toolkit).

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

The Dockerfile traces `/docker-entrypoint.sh nginx -g 'daemon off;'`. `--probe` curls `http://127.0.0.1/` and retries until nginx answers, so the welcome page is part of the trace even while the server is still starting. `--runtime` also copies the certificate store, zoneinfo, and the name-lookup libraries this image has. That is the same command the upstream image runs.

## What one request kept

nginx, `index.html`, `mime.types`, `nginx.conf`, `conf.d/default.conf`, the entrypoint scripts under `/docker-entrypoint.d`, the shell, and the libraries those programs loaded: `libc`, `libssl`, `libcrypto`, `libpcre2`, and `libz`. The entrypoint also opened `awk`, `find`, `grep`, and `sed`.

The rest of Debian is gone: `apt`, dpkg metadata, documentation, and the other programs this request never ran. `curl` was only the probe, so it is gone too. A process that breaks out of nginx does not find them in the image. The shell and `awk`, `find`, `grep`, and `sed` are still there, because the entrypoint ran them.

## What a later request can still need

`--runtime` keeps the certificate store, zoneinfo, and name lookup. A probe that only requests `/` still does not open an error page or a dynamic module. These paths exist in `nginx:1.27` and stay out until a probe opens them or you pass them to `export`.

| Left out | Loaded when |
| --- | --- |
| Dynamic modules in `/usr/lib/nginx/modules`: `ngx_http_js`, `ngx_http_image_filter`, `ngx_http_xslt_filter`, `ngx_http_geoip`, `ngx_stream_js`, `ngx_stream_geoip` | A config uses `load_module`. Their libraries are gone as well: `libgd`, `libxml2`, `libxslt`, and `njs`. |
| `/usr/share/nginx/html/50x.html` | Any response other than the welcome page. `/` was the only HTML file opened. |
| `/etc/nginx/fastcgi_params`, `scgi_params`, `uwsgi_params` | A `location` includes them. |
| `/usr/lib/locale/C.utf8` | A locale-sensitive path. |
| `/usr/bin/envsubst` | A template under `/etc/nginx/templates`. The script `20-envsubst-on-templates.sh` was copied. This image ships no templates, so `envsubst` never ran. |
| OpenSSL `ossl-modules/legacy.so` | An old cipher or digest. |

The rest of the 5,112 removed files are the Debian userland this request never touches: apt and dpkg metadata, documentation, and extra programs. `curl` is one of them. It was only the probe, so it is not part of the server image.

Put a path back by naming it on `export`. `--config` copies a file or directory. `--binary` copies a program together with its libraries.

```bash
/docker-image-toolkit export --path=/export \
  --runtime \
  --config /usr/share/nginx/html/50x.html \
  --config /etc/nginx/fastcgi_params \
  --binary /usr/bin/envsubst \
  --probe 'curl --fail --silent http://127.0.0.1/' \
  -- /docker-entrypoint.sh nginx -g 'daemon off;'
```

`--runtime` copies `libnss_dns.so.2`, `libnss_files.so.2`, and `libresolv.so.2` from whichever directory this architecture uses. Pass `/usr/lib/nginx/modules` with `--config` when the config loads a dynamic module, and pass that module's own libraries the same way.
