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

var applyCmd = &cobra.Command{
	Use:   "apply [flags] -- command [arguments]",
	Short: "Minimize a command and print a scratch stage",
	Long: `Run a command and copy the files it needs into --path, the same way
export does. Print a scratch stage whose ENTRYPOINT is that command.
Name the stage that runs apply "development".`,
	Example:      `  docker-image-toolkit apply --path /export -- /usr/bin/my-program`,
	SilenceUsage: true,
	RunE:         runApply,
}

func runApply(cmd *cobra.Command, args []string) error {
	if len(args) == 0 && len(binaries) == 0 && len(configs) == 0 {
		return fmt.Errorf("nothing to apply. Pass the image command after --, for example -- /usr/bin/my-program")
	}
	suppressVolumeReport = true
	defer func() { suppressVolumeReport = false }()
	if err := exeee(args); err != nil {
		return err
	}
	fmt.Fprint(os.Stdout, scratchStage(args, exportPath, volumeDirectories(seenWriteOnly)))
	return nil
}

func scratchStage(command []string, copyPath string, volumes []string) string {
	var b strings.Builder
	b.WriteString("FROM scratch\n")
	b.WriteString("COPY --from=development " + copyPath + " /\n")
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
	return b.String()
}

func init() {
	rootCmd.AddCommand(applyCmd)
	applyCmd.Flags().StringVar(&exportPath, "path", "/export", "directory that receives the minimized filesystem")
	applyCmd.Flags().StringArrayVarP(&binaries, "binary", "b", binaries, "executable to copy with its libraries")
	applyCmd.Flags().StringArrayVarP(&configs, "config", "c", configs, "file or directory to copy unchanged")
	applyCmd.Flags().StringArrayVarP(&probes, "probe", "", probes, "shell command to run while tracing, for servers")
	applyCmd.Flags().BoolVarP(&verbose, "verbose", "", false, "log every file copied")
}
