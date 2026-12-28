package kor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/yonahd/kor/cmd/kor/crds"
	"github.com/yonahd/kor/cmd/kor/flags"
	"github.com/yonahd/kor/cmd/kor/resources"
	"github.com/yonahd/kor/pkg/core"
	"github.com/yonahd/kor/pkg/filters"
	"github.com/yonahd/kor/pkg/kor"
	"github.com/yonahd/kor/pkg/utils"
)

func execName() string {
	n := "kor"
	if strings.HasPrefix(filepath.Base(os.Args[0]), "kubectl-") {
		return "kubectl-" + n
	}

	return n
}

var rootCmd = &cobra.Command{
	Use:   execName(),
	Short: "kor - a CLI to discover unused Kubernetes resources",
	Long: `kor is a CLI to discover unused Kubernetes resources
	kor can currently discover unused configmaps and secrets`,
	Args: cobra.MinimumNArgs(1),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if flags.Opts.Timeout < 0 {
			return fmt.Errorf("--timeout must not be negative, got %s", flags.Opts.Timeout)
		}
		flags.FilterOptions.Context = runContext(cmd)
		if shouldSkipKubeInitialization(cmd) {
			return nil
		}

		if flags.Opts.ClusterName == "" {
			flags.Opts.ClusterName = core.GetClusterName(flags.Kubeconfig)
		}

		initKindsList(flags.FilterOptions.Context)
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		resourceNames := args[0]

		clientset := core.GetKubeClient(flags.Kubeconfig)
		apiExtClient := core.GetAPIExtensionsClient(flags.Kubeconfig)
		dynamicClient := core.GetDynamicClient(flags.Kubeconfig)

		if response, err := kor.GetUnusedMulti(resourceNames, flags.FilterOptions, clientset, apiExtClient, dynamicClient, flags.OutputFormat, flags.Opts); err != nil {
			fmt.Println(err)
		} else {
			utils.PrintLogo(flags.OutputFormat, flags.Opts.ClusterName)
			fmt.Println(response)
		}
	},
}

func init() {
	initFlags()
	initViper()
	addFilterOptionsFlag(rootCmd, flags.FilterOptions)
	rootCmd.AddCommand(resources.Commands()...)
	rootCmd.AddCommand(crds.Commands()...)
}

// initKindsList discovers the cluster's resource kinds. The discovery client
// takes no context, so the call runs in the background and is abandoned when
// ctx ends; otherwise an unresponsive API server would hang kor regardless of
// --timeout.
func initKindsList(ctx context.Context) {
	// Only initialize if not already done
	if core.ResourceKindList != nil {
		return
	}
	clientset := core.GetKubeClient(flags.Kubeconfig)
	done := make(chan map[string]core.ResourceKind, 1)
	go func() {
		kinds, _ := core.GetResourceKinds(clientset)
		done <- kinds
	}()
	select {
	case core.ResourceKindList = <-done:
	case <-ctx.Done():
		fmt.Fprintf(os.Stderr, "Failed to discover resource kinds: %v\n", ctx.Err())
	}
}

func initFlags() {
	rootCmd.PersistentFlags().StringVarP(&flags.Kubeconfig, "kubeconfig", "k", "", "Path to kubeconfig file (optional)")
	rootCmd.PersistentFlags().StringVarP(&flags.OutputFormat, "output", "o", "table", "Output format (table, json or yaml)")
	rootCmd.PersistentFlags().StringVar(&flags.Opts.WebhookURL, "slack-webhook-url", "", "Slack webhook URL to send notifications to")
	rootCmd.PersistentFlags().StringVar(&flags.Opts.Channel, "slack-channel", "", "Slack channel to send notifications to, requires --slack-auth-token to be set")
	rootCmd.PersistentFlags().StringVar(&flags.Opts.Token, "slack-auth-token", "", "Slack auth token to send notifications to, requires --slack-channel to be set")
	rootCmd.PersistentFlags().StringVar(&flags.Opts.ClusterName, "cluster-name", "", "Override the cluster name shown in CLI output and Slack notifications")
	rootCmd.PersistentFlags().BoolVar(&flags.Opts.DeleteFlag, "delete", false, "Delete unused resources")
	rootCmd.PersistentFlags().BoolVar(&flags.Opts.NoInteractive, "no-interactive", false, "Do not prompt for confirmation when deleting resources. Be careful when using this flag!")
	rootCmd.PersistentFlags().BoolVarP(&flags.Opts.Verbose, "verbose", "v", false, "Verbose output (print empty namespaces)")
	rootCmd.PersistentFlags().StringVar(&flags.Opts.GroupBy, "group-by", "namespace", "Group output by (namespace, resource)")
	rootCmd.PersistentFlags().DurationVar(&flags.Opts.Timeout, "timeout", 0, "Maximum time for Kubernetes API calls, e.g. 30s or 5m (0 means no limit). Applies to the whole run, including waiting for --delete confirmation; for the exporter, to each collection cycle")
	rootCmd.PersistentFlags().BoolVar(&flags.Opts.ShowReason, "show-reason", false, "Print reason resource is considered unused")
}

func initViper() {
	if err := viper.BindEnv("slack-webhook-url", "SLACK_WEBHOOK_URL"); err != nil {
		fmt.Printf("Error binding SLACK_WEBHOOK_URL: %v\n", err)
	}
	if err := viper.BindEnv("slack-auth-token", "SLACK_AUTH_TOKEN"); err != nil {
		fmt.Printf("Error binding SLACK_AUTH_TOKEN: %v\n", err)
	}

	viper.AutomaticEnv()

	if err := viper.BindPFlag("slack-webhook-url", rootCmd.PersistentFlags().Lookup("slack-webhook-url")); err != nil {
		fmt.Printf("Error binding flag --slack-webhook-url: %v\n", err)
	}

	if err := viper.BindPFlag("slack-auth-token", rootCmd.PersistentFlags().Lookup("slack-auth-token")); err != nil {
		fmt.Printf("Error binding flag --slack-auth-token: %v\n", err)
	}

	flags.Opts.WebhookURL = viper.GetString("slack-webhook-url")
	flags.Opts.Token = viper.GetString("slack-auth-token")

	flags.Opts.WebhookURL = os.ExpandEnv(flags.Opts.WebhookURL)
	flags.Opts.Token = os.ExpandEnv(flags.Opts.Token)
}

func Execute() {
	ExecuteContext(context.Background())
}

func ExecuteContext(parent context.Context) {
	if parent == nil {
		parent = context.Background()
	}
	_ = rootCmd.ParseFlags(os.Args)
	if err := flags.FilterOptions.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error while validating filter options '%s'", err)
		os.Exit(1)
	}
	flags.FilterOptions.Modify()
	defer cancelRunTimeout()
	if err := rootCmd.ExecuteContext(parent); err != nil {
		fmt.Fprintf(os.Stderr, "Error while executing your CLI '%s'", err)
		os.Exit(1)
	}
	// Scanners report API errors on stderr and carry on, so a run whose
	// context ended still prints a result. Exit non-zero so that partial
	// result is not mistaken for "nothing unused".
	if err := incompleteRunError(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		cancelRunTimeout()
		os.Exit(1)
	}
}

var (
	// runCtx is the context runContext returned for the current run.
	runCtx context.Context
	// cancelRunTimeout releases the deadline set by runContext; a no-op until then.
	cancelRunTimeout context.CancelFunc = func() {}
)

// incompleteRunError reports whether the run's context ended before the
// command returned, which means its output may be missing resources.
func incompleteRunError() error {
	if runCtx == nil {
		return nil
	}
	err := runCtx.Err()
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("timed out after %s (--timeout), the results may be incomplete", flags.Opts.Timeout)
	default:
		return fmt.Errorf("interrupted, the results may be incomplete: %w", err)
	}
}

// runContext returns the context for Kubernetes API calls of cmd. With
// --timeout set, one-shot commands get a deadline for the whole run; the
// exporter is long-running and applies the timeout to each collection cycle
// itself, so it keeps the undeadlined command context.
func runContext(cmd *cobra.Command) context.Context {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	if flags.Opts.Timeout > 0 && cmd.Name() != exporterCmd.Name() {
		ctx, cancelRunTimeout = context.WithTimeout(ctx, flags.Opts.Timeout)
	}
	runCtx = ctx
	return ctx
}

func addFilterOptionsFlag(cmd *cobra.Command, opts *filters.Options) {
	cmd.PersistentFlags().StringSliceVarP(&opts.ExcludeLabels, "exclude-labels", "l", opts.ExcludeLabels, "Selector to filter out, Example: --exclude-labels key1=value1,key2=value2. If --include-labels is set, --exclude-labels will be ignored")
	cmd.PersistentFlags().StringVar(&opts.NewerThan, "newer-than", opts.NewerThan, "The maximum age of the resources to be considered unused. This flag cannot be used together with older-than flag. Example: --newer-than=1h2m")
	cmd.PersistentFlags().StringVar(&opts.OlderThan, "older-than", opts.OlderThan, "The minimum age of the resources to be considered unused. This flag cannot be used together with newer-than flag. Example: --older-than=1h2m")
	cmd.PersistentFlags().StringVar(&opts.IncludeLabels, "include-labels", opts.IncludeLabels, "Selector to filter in, Example: --include-labels key1=value1 (currently supports one label)")
	cmd.PersistentFlags().StringSliceVarP(&opts.ExcludeNamespaces, "exclude-namespaces", "e", opts.ExcludeNamespaces, "Namespaces to be excluded, split by commas. Example: --exclude-namespaces ns1,ns2,ns3. If --include-namespaces is set, --exclude-namespaces will be ignored")
	cmd.PersistentFlags().StringSliceVarP(&opts.IncludeNamespaces, "include-namespaces", "n", opts.IncludeNamespaces, "Namespaces to run on, split by commas. Example: --include-namespaces ns1,ns2,ns3. If set, non-namespaced resources will be ignored")
	cmd.PersistentFlags().BoolVar(&opts.IgnoreOwnerReferences, "ignore-owner-references", false, "Skip resources that have ownerReferences set (for all resource types)")
	cmd.PersistentFlags().BoolVar(&opts.SkipNamespaceValidation, "skip-namespace-validation", false, "Skip namespace existence validation (requires --include-namespaces). Use in permission-limited clusters with only Role/RoleBinding")
}

// shouldSkipKubeInitialization determines if a command should skip kubeconfig initialization.
func shouldSkipKubeInitialization(cmd *cobra.Command) bool {
	cmdName := cmd.Name()

	if cmdName == "version" || cmdName == "help" || cmdName == "completion" {
		return true
	}

	if cmd.Parent() != nil && cmd.Parent().Name() == "completion" {
		return true
	}

	shellCompletionCommands := []string{"bash", "zsh", "fish", "powershell"}
	for _, shellCmd := range shellCompletionCommands {
		if cmdName == shellCmd {
			return true
		}
	}

	return false
}
