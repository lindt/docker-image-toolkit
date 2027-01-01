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
        completion  Generate the autocompletion script for the specified shell
        export      Copy the files a command needs
        help        Help about any command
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
