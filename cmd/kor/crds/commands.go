package crds

import "github.com/spf13/cobra"

// rootCmd only collects the commands of this package, which register themselves on it
// in their init functions. The kor root command takes them over through Commands.
var rootCmd = &cobra.Command{}

// Commands returns the subcommands that find unused CRD-backed resources.
func Commands() []*cobra.Command {
	return rootCmd.Commands()
}
