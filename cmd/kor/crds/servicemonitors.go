package crds

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yonahd/kor/cmd/kor/flags"
	"github.com/yonahd/kor/pkg/core"
	"github.com/yonahd/kor/pkg/kor/crds"
	"github.com/yonahd/kor/pkg/utils"
)

var serviceMonitorCmd = &cobra.Command{
	Use:     "servicemonitor",
	Aliases: []string{"smon", "servicemonitors"},
	Short:   "Gets unused Prometheus Operator service monitors",
	Args:    cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		outputFormat, opts := flags.OutputFormat, flags.Opts
		clientset := core.GetKubeClient(flags.Kubeconfig)
		dynamicClient := core.GetDynamicClient(flags.Kubeconfig)

		if response, err := crds.GetUnusedServiceMonitors(flags.FilterOptions, clientset, dynamicClient, outputFormat, opts); err != nil {
			fmt.Println(err)
		} else {
			utils.PrintLogo(outputFormat, opts.ClusterName)
			fmt.Println(response)
		}
	},
}

func init() {
	rootCmd.AddCommand(serviceMonitorCmd)
}
