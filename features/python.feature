@disableMissingFeatureDescription
Feature: Python

  # ubuntu, debian, redhat, ...
  @disableTooLongStep
  Scenario: standard
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add python3

      COPY docker-image-toolkit /docker-image-toolkit
      RUN export PYTHONDONTWRITEBYTECODE=1 && /docker-image-toolkit export --path=/export -- /usr/bin/python3.14 -B -c "print('hello')"

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then instantiating the image with command «/usr/bin/python3.14 -c print('huhuhi')» results in
      """
      huhuhi
      """
    Then it contains the following files
      """
      lib/ld-musl-x86_64.so.1
      usr/bin/python3.14
      usr/lib/libpython3.14.so.1.0
      usr/lib/python3.14/encodings/__init__.py
      usr/lib/python3.14/encodings/aliases.py
      usr/lib/python3.14/encodings/utf_8.py
      usr/lib/python3.14/linecache.py
      usr/lib/python3.14/os.py
      """

  Scenario: usage of environment
    Given a file «foo.py» is created
      """
      #!/usr/bin/env python3
      print('worked')
      """
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add python3

      COPY docker-image-toolkit /docker-image-toolkit
      COPY foo.py /foo.py
      RUN chmod +x /foo.py

      RUN /docker-image-toolkit export --path=/export -- /foo.py

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then instantiating the image with command «/foo.py» results in
      """
      worked
      """
    Then it contains the following files
      """
      bin/busybox
      foo.py
      lib/ld-musl-x86_64.so.1
      usr/bin/env
      usr/bin/python3
      usr/bin/python3.14
      usr/lib/libpython3.14.so.1.0
      usr/lib/python3.14/encodings/__init__.py
      usr/lib/python3.14/encodings/aliases.py
      usr/lib/python3.14/encodings/utf_8.py
      usr/lib/python3.14/os.py
      """

  @disableTooLongStep
  Scenario: An option before the program
    Given a file «foo.py» is created
      """
      #!/usr/bin/env -S python3
      print('worked')
      """
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add python3 coreutils

      COPY docker-image-toolkit /docker-image-toolkit
      COPY foo.py /foo.py
      RUN chmod +x /foo.py

      RUN /docker-image-toolkit export --path=/export -- /foo.py

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then instantiating the image with command «/foo.py» results in
      """
      worked
      """
    Then it contains the following files
      """
      foo.py
      lib/ld-musl-x86_64.so.1
      usr/bin/env
      usr/bin/python3
      usr/bin/python3.14
      usr/lib/libpython3.14.so.1.0
      usr/lib/python3.14/encodings/__init__.py
      usr/lib/python3.14/encodings/aliases.py
      usr/lib/python3.14/encodings/utf_8.py
      usr/lib/python3.14/os.py
      """

  Scenario: dynamic libraries
    Given a file «foo.py» is created
      """
      import json

      print(json.dumps({"foo": "bar"}))
      """
    And a file «foo.sh» is created
      """
      #!/bin/sh
      /usr/bin/python3.14 /foo.py
      """
    And created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add python3


      COPY docker-image-toolkit /docker-image-toolkit
      COPY foo.py /foo.py
      COPY foo.sh /foo.sh

      RUN /docker-image-toolkit export --path=/export -- sh /foo.sh

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/sh
      foo.py
      foo.sh
      lib/ld-musl-x86_64.so.1
      usr/bin/python3.14
      usr/lib/libpython3.14.so.1.0
      usr/lib/python3.14/collections/__init__.py
      usr/lib/python3.14/copyreg.py
      usr/lib/python3.14/encodings/__init__.py
      usr/lib/python3.14/encodings/aliases.py
      usr/lib/python3.14/encodings/utf_8.py
      usr/lib/python3.14/enum.py
      usr/lib/python3.14/functools.py
      usr/lib/python3.14/json/__init__.py
      usr/lib/python3.14/json/decoder.py
      usr/lib/python3.14/json/encoder.py
      usr/lib/python3.14/json/scanner.py
      usr/lib/python3.14/keyword.py
      usr/lib/python3.14/lib-dynload/_json.cpython-314-x86_64-linux-musl.so
      usr/lib/python3.14/operator.py
      usr/lib/python3.14/os.py
      usr/lib/python3.14/re/__init__.py
      usr/lib/python3.14/re/_casefix.py
      usr/lib/python3.14/re/_compiler.py
      usr/lib/python3.14/re/_constants.py
      usr/lib/python3.14/re/_parser.py
      usr/lib/python3.14/reprlib.py
      usr/lib/python3.14/types.py
      """
    Then instantiating the image with command «/usr/bin/python3.14 /foo.py» results in
      """
      {"foo": "bar"}
      """

  @disableTooLongStep
  Scenario: standard with link
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add python3

      COPY docker-image-toolkit /docker-image-toolkit
      RUN export PYTHONDONTWRITEBYTECODE=1 && /docker-image-toolkit export --path=/export -- /usr/bin/python3 -B -c "print('hello')"

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      lib/ld-musl-x86_64.so.1
      usr/bin/python3
      usr/bin/python3.14
      usr/lib/libpython3.14.so.1.0
      usr/lib/python3.14/encodings/__init__.py
      usr/lib/python3.14/encodings/aliases.py
      usr/lib/python3.14/encodings/utf_8.py
      usr/lib/python3.14/linecache.py
      usr/lib/python3.14/os.py
      """
    Then instantiating the image with command «/usr/bin/python3 -c print('huhuhi')» results in
      """
      huhuhi
      """
