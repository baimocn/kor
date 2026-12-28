package resources

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yonahd/kor/cmd/kor/flags"
	"github.com/yonahd/kor/pkg/core"
	"github.com/yonahd/kor/pkg/kor/resources"
	"github.com/yonahd/kor/pkg/utils"
)

var crdCmd = &cobra.Command{
	Use:     "customresourcedefinition",
	Aliases: []string{"crd", "crds", "customresourcedefinitions"},
	Short:   "Gets unused crds",
	Args:    cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		outputFormat, opts := flags.OutputFormat, flags.Opts
		apiExtClient := core.GetAPIExtensionsClient(flags.Kubeconfig)
		dynamicClient := core.GetDynamicClient(flags.Kubeconfig)

		if response, err := resources.GetUnusedCrds(flags.FilterOptions, apiExtClient, dynamicClient, outputFormat, opts); err != nil {
			fmt.Println(err)
		} else {
			utils.PrintLogo(outputFormat, opts.ClusterName)
			fmt.Println(response)
		}

	},
}

func init() {
	rootCmd.AddCommand(crdCmd)
}
