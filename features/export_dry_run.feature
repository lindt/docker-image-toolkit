Feature: Export Dry Run

  As a developer
  I want to specify a dry run command
  so that the images is minimized to exactly this command

  Scenario: simple build
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN echo '#!/bin/sh' > /my_command && chmod +x /my_command

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- sh ./my_command

      FROM scratch
      COPY --from=development /export /

      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_command
      """

  Scenario: failing call
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- /bin/false

      FROM scratch
      COPY --from=development /export /

      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/false
      lib/ld-musl-x86_64.so.1
      """

  Scenario: segfault
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add --no-cache gcc musl-dev
      RUN printf '%s\n' 'int main(void){*(volatile int*)0=1;}' > /crash.c && gcc -o /crash /crash.c

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- /crash

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      crash
      lib/ld-musl-x86_64.so.1
      """

  Scenario: ping
    Given created a Docker build description like this
      """
      FROM ubuntu:24.04 as development

      ENV DEBIAN_FRONTEND=noninteractive
      RUN apt-get update && apt-get install -y --no-install-recommends iputils-ping

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- ping -c 1 -W 1 example.com

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      lib/x86_64-linux-gnu/ld-linux-x86-64.so.2
      lib/x86_64-linux-gnu/libc.so.6
      lib/x86_64-linux-gnu/libcap.so.2
      lib/x86_64-linux-gnu/libcap.so.2.66
      lib/x86_64-linux-gnu/libidn2.so.0
      lib/x86_64-linux-gnu/libidn2.so.0.4.0
      lib/x86_64-linux-gnu/libunistring.so.5
      lib/x86_64-linux-gnu/libunistring.so.5.0.0
      lib64/ld-linux-x86-64.so.2
      usr/bin/ping
      """

  Scenario: simple build «execve syscall»
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN echo '#!/bin/sh' > /my_command && echo "/my_command2" >> /my_command && chmod +x /my_command
      RUN echo '#!/bin/sh' > /my_command2 && chmod +x /my_command2

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- sh ./my_command

      FROM scratch
      COPY --from=development /export /

      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_command
      my_command2
      """

  Scenario: chaining
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN echo '#!/bin/sh' > /my_command && echo "echo test" >> /my_command && chmod +x /my_command
      RUN echo '#!/bin/sh' > /my_command2 && echo "echo test" >> /my_command2 && chmod +x /my_command2

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export \
        --path=/export -- ./my_command -- ./my_command2

      FROM scratch
      COPY --from=development /export /

      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_command
      my_command2
      """

  Scenario: probe
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN echo hello > /my_file

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export \
        --probe "touch /request" -- \
        sh -c 'while [ ! -f /request ]; do sleep 0.05; done; cat /my_file'

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/cat
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_file
      request
      """

  Scenario: follows exec
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN touch /my_file

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- sh -c "cat /my_file"

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/cat
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_file
      """

  @disableUnknownVariable
  Scenario: plain fork
    Given a file «fork.c» is created
      """
      #include <stdio.h>
      #include <unistd.h>

      int openFile(const char *filename)
      {
          if (!fopen(filename, "r"))
          {
              printf("Failed to open input file\n");
              return 1;
          }
          return 0;
      }

      int main() {
        if (fork() == 0) {
          printf("child\n");
          return openFile("child");
        } else {
          printf("parent\n");
          return openFile("parent");
        }
      }
      """
    And created a Docker build description like this
      """
      FROM ubuntu:24.04 as development

      RUN apt update && apt-get install -y gcc

      COPY docker-image-toolkit /docker-image-toolkit
      COPY fork.c /fork.c
      RUN touch /child /parent && gcc /fork.c -o/fork && /fork

      RUN /docker-image-toolkit export --path=/export -- /fork

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      child
      fork
      lib/x86_64-linux-gnu/ld-linux-x86-64.so.2
      lib/x86_64-linux-gnu/libc.so.6
      lib64/ld-linux-x86-64.so.2
      parent
      """

  Scenario: supports «execve»
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN touch /my_file
      RUN echo '#!/bin/sh' > /my_command && \
        echo 'cat /my_file' >> /my_command && \
        chmod +x /my_command

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- ./my_command

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/cat
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_command
      my_file
      """

  Scenario: supports forking
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN touch /forked_file
      RUN touch /non_forked_file
      RUN echo '#!/bin/sh' > /my_command && \
        echo 'cat /forked_file&' >> /my_command && \
        echo 'cat /non_forked_file' >> /my_command && \
        echo 'wait' >> /my_command && \
        chmod +x /my_command

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export \
        --path=/export -- ./my_command

      FROM scratch
      COPY --from=development /export /

      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/cat
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_command
      forked_file
      non_forked_file
      """

  Scenario: missing command
    When I execute «/bin/docker-image-toolkit export -- /no/such» and it fails
    Then I get
      """
      Error: could not find "/no/such". Pass a command that exists after --
      """

  Scenario: cannot copy a device
    When I execute «/bin/docker-image-toolkit export --config /dev/null» and it fails
    Then I get
      """
      Error: cannot copy "/dev/null": not a regular file or directory. Pass --config with a file or directory
      """
