package resources

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yonahd/kor/cmd/kor/flags"
	"github.com/yonahd/kor/pkg/core"
	"github.com/yonahd/kor/pkg/kor/resources"
	"github.com/yonahd/kor/pkg/utils"
)

var configmapCmd = &cobra.Command{
	Use:     "configmap",
	Aliases: []string{"cm", "configmaps"},
	Short:   "Gets unused configmaps",
	Args:    cobra.ExactArgs(0),
	Run: func(cmd *cobra.Command, args []string) {
		outputFormat, opts := flags.OutputFormat, flags.Opts
		clientset := core.GetKubeClient(flags.Kubeconfig)
		dynamicClient := core.GetDynamicClient(flags.Kubeconfig)

		if response, err := resources.GetUnusedConfigmaps(flags.FilterOptions, clientset, dynamicClient, outputFormat, opts); err != nil {
			fmt.Println(err)
		} else {
			utils.PrintLogo(outputFormat, opts.ClusterName)
			fmt.Println(response)
		}
	},
}

func init() {
	rootCmd.AddCommand(configmapCmd)
}
