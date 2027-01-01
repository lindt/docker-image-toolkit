@disableMissingFeatureDescription
Feature: NGINX

  # TODO: deal about /var/run/*.pid
  @disableUnknownVariable @skip
  Scenario: Usage
    Given created a Docker build description like this
      """
      FROM nginx:1.30.9-alpine as development

      RUN echo "#!/bin/sh" > /probe.sh \
       && echo "set -e" >> /probe.sh \
       && echo "sleep 1s" >> /probe.sh \
       && echo "curl --fail http://localhost" >> probe.sh \
       && chmod +x /probe.sh

      COPY docker-image-toolkit /docker-image-toolkit
      RUN ! ./probe.sh
      RUN /docker-image-toolkit export \
        --path /export --probe /probe.sh -- nginx -g 'daemon off;'

      FROM scratch
      COPY --from=development /export /

      CMD ["/usr/sbin/nginx", "-g", "daemon off;"]
      """
    When I build this docker image
    Then instantiating this image in the background with
      | options                                                                     |
      | -p=8080:80 --tmpfs=/var/cache/nginx --tmpfs=/var/log/nginx --tmpfs=/var/run |
    Then the image contains the following files
      """
      lib/ld-musl-x86_64.so.1
      usr/lib/libcrypto.so.3
      usr/lib/libpcre2-8.so.0
      usr/lib/libpcre2-8.so.0.16.1
      usr/lib/libssl.so.3
      usr/lib/libz.so.1
      usr/lib/libz.so.1.3.2
      usr/sbin/nginx
      usr/share/nginx/html/index.html
      var/run/nginx.pid
      """
    Then running «curl -s http://localhost:8080» results in
      """
      <!DOCTYPE html>
      <html>
      <head>
      <title>Welcome to nginx!</title>
      <style>
      html { color-scheme: light dark; }
      body { width: 35em; margin: 0 auto;
      font-family: Tahoma, Verdana, Arial, sans-serif; }
      </style>
      </head>
      <body>
      <h1>Welcome to nginx!</h1>
      <p>If you see this page, nginx is successfully installed and working.
      Further configuration is required for the web server, reverse proxy, 
      API gateway, load balancer, content cache, or other features.</p>

      <p>For online documentation and support please refer to
      <a href="https://nginx.org/">nginx.org</a>.<br/>
      To engage with the community please visit
      <a href="https://community.nginx.org/">community.nginx.org</a>.<br/>
      For enterprise grade support, professional services, additional 
      security features and capabilities please refer to
      <a href="https://f5.com/nginx">f5.com/nginx</a>.</p>

      <p><em>Thank you for using nginx.</em></p>
      </body>
      </html>
      """
