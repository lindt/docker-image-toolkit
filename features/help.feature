Feature: Help

  As a developer,
  I want to get a help,
  so that I know how to use this tool.

  Scenario: General
    When I execute «docker-image-toolkit»
    Then I get
      """
      Trace a command and copy just the files it needs into a directory.
      Copy that directory into a scratch image.

        docker-image-toolkit export --path /export -- /usr/bin/my-program

      Usage:
        docker-image-toolkit [command]

      Available Commands:
        apply       Minimize a command and print a scratch stage
        completion  Generate the autocompletion script for the specified shell
        export      Copy the files a command needs
        help        Help about any command
        inspect     List unused files in this container
        scan        Report risky files in a filesystem
        unused      List files a command did not use
        validate    Prove the minimized filesystem still runs

      Flags:
        -h, --help   help for docker-image-toolkit

      Use "docker-image-toolkit [command] --help" for more information about a command.
      """

  Scenario: export
    When I execute «docker-image-toolkit export --help»
    Then I get
      """
      Run a command and copy the binaries, libraries, and files it uses
      into --path. Copy that directory into a scratch image.
      A file opened only for writing is not copied. Its directory is printed as a volume.

      Usage:
        docker-image-toolkit export [flags] -- command [arguments]

      Examples:
        docker-image-toolkit export --path /export -- /usr/bin/my-program

        docker-image-toolkit export --path /export --binary /bin/sh --config /etc/myapp -- /usr/bin/my-program

      Flags:
        -b, --binary stringArray   executable to copy with its libraries
        -c, --config stringArray   file or directory to copy unchanged
        -h, --help                 help for export
            --path string          directory that receives the minimized filesystem (default "/export")
            --probe stringArray    shell command to run while tracing, for servers
            --verbose              log every file copied
      """

  Scenario: validate
    When I execute «docker-image-toolkit validate --help»
    Then I get
      """
      Print the files in --path, then certificates, zoneinfo, locales, and
      templates that were not copied. Run the command inside --path, which is
      the filesystem the scratch image will contain.

      Usage:
        docker-image-toolkit validate [flags] -- command [arguments]

      Examples:
        docker-image-toolkit validate --path /export -- /usr/bin/my-program

      Flags:
        -h, --help          help for validate
            --path string   minimized filesystem that export wrote (default "/export")
      """

  Scenario: apply
    When I execute «docker-image-toolkit apply --help»
    Then I get
      """
      Run a command and copy the files it needs into --path, the same way
      export does. Print a scratch stage whose ENTRYPOINT is that command.
      Name the stage that runs apply "development".

      Usage:
        docker-image-toolkit apply [flags] -- command [arguments]

      Examples:
        docker-image-toolkit apply --path /export -- /usr/bin/my-program

      Flags:
        -b, --binary stringArray   executable to copy with its libraries
        -c, --config stringArray   file or directory to copy unchanged
        -h, --help                 help for apply
            --path string          directory that receives the minimized filesystem (default "/export")
            --probe stringArray    shell command to run while tracing, for servers
            --verbose              log every file copied
      """

  Scenario: inspect
    When I execute «docker-image-toolkit inspect --help»
    Then I get
      """
      Run a command and print files and directories it did not open.
      A directory is printed once when every file under it was unused.

      Usage:
        docker-image-toolkit inspect [flags] -- command [arguments]

      Examples:
        docker-image-toolkit inspect --within /app -- /start.sh

      Flags:
        -h, --help            help for inspect
            --within string   directory to scan for files the command did not open (default "/")
      """

  Scenario: scan
    When I execute «docker-image-toolkit scan --help»
    Then I get
      """
      Report setuid and setgid binaries, world-writable paths, private keys,
      and unlocked /etc/shadow accounts. This is not a vulnerability database.

      Usage:
        docker-image-toolkit scan [flags]

      Examples:
        docker-image-toolkit scan --path /

      Flags:
        -h, --help          help for scan
            --path string   filesystem to scan (default "/")
      """
