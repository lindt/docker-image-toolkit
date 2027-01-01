Feature: Scan

  As a developer
  I want risky files in an image named
  so that a privileged binary or a private key is not a surprise

  @disableTooLongStep
  Scenario: risky files
    Given created a Docker build description like this
      """
      FROM alpine:3.25

      COPY docker-image-toolkit /docker-image-toolkit
      RUN mkdir -p /opt/app/etc \
       && printf '%s\n' '-----BEGIN OPENSSH PRIVATE KEY-----' > /opt/app/id_rsa \
       && echo data > /opt/app/public.txt \
       && chmod 666 /opt/app/public.txt \
       && echo '#!/bin/sh' > /opt/app/su \
       && chmod 4755 /opt/app/su \
       && echo 'root:$6$hash:19000:0:99999:7:::' > /opt/app/etc/shadow \
       && echo 'locked:!:19000:0:99999:7:::' >> /opt/app/etc/shadow
      """
    When I build this docker image
    Then instantiating the image with command «/docker-image-toolkit scan --path /opt/app» results in
      """
      private-key: /opt/app/id_rsa
      setuid: /opt/app/su
      unlocked-account: root
      world-writable: /opt/app/public.txt
      """
