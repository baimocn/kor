package resources

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yonahd/kor/cmd/kor/flags"
	"github.com/yonahd/kor/pkg/core"
	"github.com/yonahd/kor/pkg/kor/resources"
	"github.com/yonahd/kor/pkg/utils"
)

var volumeAttachmentCmd = &cobra.Command{
	Use:     "volumeattachment",
	Aliases: []string{"volumeattachments"},
	Short:   "Gets unused volumeattachments",
	Args:    cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		outputFormat, opts := flags.OutputFormat, flags.Opts
		clientset := core.GetKubeClient(flags.Kubeconfig)

		if response, err := resources.GetUnusedVolumeAttachments(flags.FilterOptions, clientset, outputFormat, opts); err != nil {
			fmt.Println(err)
		} else {
			utils.PrintLogo(outputFormat, opts.ClusterName)
			fmt.Println(response)
		}
	},
}

func init() {
	rootCmd.AddCommand(volumeAttachmentCmd)
}
