//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var applyTag string
var applyFrom string
var imageUser string

// imageUserEnv carries --user into the export that runs inside --from.
const imageUserEnv = "DOCKER_IMAGE_TOOLKIT_USER"

var applyCmd = &cobra.Command{
	Use:   "apply [flags] -- command [arguments]",
	Short: "Build a scratch image of a command",
	Long: `Build a scratch image of the files a command needs.
Pass --from with the image that contains the command and --tag with the name to write.
Without those flags, copy the files into --path and print the scratch stage.
That stage is followed by certificates, zoneinfo, locales, and templates that were left out.
With --tag, the image name is printed and then the docker run command, with a tmpfs mount for each volume.
--user sets the user of that image. The stage then has USER and COPY --chown, and the run command adds --user, --cap-drop=ALL, and --security-opt no-new-privileges.
A port below 1024, or a setuid file that was copied, is named on its own line.
--runtime also copies certificates, zoneinfo, and name lookup files when they are installed.
--probe is retried until it exits 0, so a server can finish starting.`,
	Example:      `  docker-image-toolkit apply --tag my-program:min --from ubuntu:24.04 -- /usr/bin/my-program`,
	SilenceUsage: true,
	RunE:         runApply,
}

func runApply(cmd *cobra.Command, args []string) error {
	user, err := normalizeUser(imageUser)
	if err != nil {
		return err
	}
	imageUser = user
	if applyTag != "" || applyFrom != "" {
		if applyFrom == "" {
			return fmt.Errorf("nothing to read. Pass --from with the image that contains the command, for example --from alpine:3.25")
		}
		if applyTag == "" {
			return fmt.Errorf("nothing to name. Pass --tag with the name of the image to write, for example --tag my-program:min")
		}
		if len(args) == 0 {
			return fmt.Errorf("nothing to apply. Pass the image command after --, for example --from alpine:3.25 -- /usr/bin/my-program")
		}
		if strings.ContainsAny(applyFrom, "\r\n") || strings.ContainsAny(applyTag, "\r\n") {
			return fmt.Errorf("image name contains a newline. Pass --from and --tag as single names")
		}
		return finishImage(applyFrom, applyTag, args)
	}
	if len(args) == 0 && len(binaries) == 0 && len(configs) == 0 {
		return fmt.Errorf("nothing to apply. Pass the image command after --, for example -- /usr/bin/my-program")
	}
	suppressVolumeReport = true
	defer func() { suppressVolumeReport = false }()
	if err := exeee(args); err != nil {
		return err
	}
	fmt.Fprint(os.Stdout, scratchStage(args, exportPath, volumeDirectories(seenWriteOnly), imageUser))
	if err := printOmissions(); err != nil {
		return err
	}
	if imageUser != "" {
		fmt.Fprint(os.Stdout, userNotes())
	}
	return nil
}

func scratchStage(command []string, copyPath string, volumes []string, user string) string {
	var b strings.Builder
	b.WriteString("FROM scratch\n")
	if user == "" {
		b.WriteString("COPY --from=development " + copyPath + " /\n")
	} else {
		b.WriteString("COPY --chown=" + user + " --from=development " + copyPath + " /\n")
	}
	if len(command) > 0 {
		b.WriteString("ENTRYPOINT [" + strconv.Quote(command[0]) + "]\n")
	}
	if len(command) > 1 {
		parts := make([]string, len(command)-1)
		for i, arg := range command[1:] {
			parts[i] = strconv.Quote(arg)
		}
		b.WriteString("CMD [" + strings.Join(parts, ", ") + "]\n")
	}
	if len(volumes) > 0 {
		parts := make([]string, len(volumes))
		for i, volume := range volumes {
			parts[i] = strconv.Quote(volume)
		}
		b.WriteString("VOLUME [" + strings.Join(parts, ", ") + "]\n")
	}
	if user != "" {
		b.WriteString("USER " + user + "\n")
	}
	return b.String()
}

// normalizeUser accepts 65534 or 65534:65534. A name needs /etc/passwd, which scratch does not have.
func normalizeUser(spec string) (string, error) {
	if spec == "" {
		return "", nil
	}
	if strings.ContainsAny(spec, " \t\r\n") {
		return "", fmt.Errorf("user contains a space. Pass --user as a numeric id, for example --user 65534:65534")
	}
	uid, gid, found := strings.Cut(spec, ":")
	if !numericID(uid) || (found && !numericID(gid)) {
		return "", fmt.Errorf("nothing to switch to. Pass --user as a numeric id, for example --user 65534:65534")
	}
	if !found {
		return uid, nil
	}
	return uid + ":" + gid, nil
}

func numericID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func init() {
	rootCmd.AddCommand(applyCmd)
	applyCmd.Flags().StringVar(&exportPath, "path", "/export", "directory that receives the minimized filesystem")
	applyCmd.Flags().StringArrayVarP(&binaries, "binary", "b", binaries, "executable to copy with its libraries")
	applyCmd.Flags().StringArrayVarP(&configs, "config", "c", configs, "file or directory to copy unchanged")
	applyCmd.Flags().StringArrayVarP(&probes, "probe", "", probes, "shell command to run while tracing, retried until it succeeds")
	applyCmd.Flags().BoolVar(&includeRuntime, "runtime", false, "copy certificates, zoneinfo, and name lookup files")
	applyCmd.Flags().BoolVarP(&verbose, "verbose", "", false, "log every file copied")
	applyCmd.Flags().StringVar(&applyFrom, "from", "", "image that contains the command")
	applyCmd.Flags().StringVar(&applyTag, "tag", "", "name of the image to write")
	applyCmd.Flags().StringVar(&imageUser, "user", "", "numeric user for the scratch image, for example 65534:65534")
}
