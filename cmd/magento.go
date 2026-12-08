package cmd

import (
	"fmt"
	"strings"

	"github.com/mygento/workplace/internal/config"
	workplaceruntime "github.com/mygento/workplace/internal/runtime"
	"github.com/spf13/cobra"
)

var magentoCmd = &cobra.Command{
	Use:   "magento [arguments...]",
	Short: "Execute Magento 2 CLI inside the PHP container",
	Long:  "Execute Magento 2 CLI commands inside the project's existing PHP container.",

	RunE: func(cmd *cobra.Command, args []string) error {
		return withMagento(cmd, args)
	},
}

func init() {
	addRuntimeFlags(magentoCmd)

	// Flags after the first positional argument belong to Magento.
	magentoCmd.Flags().SetInterspersed(false)

	rootCmd.AddCommand(magentoCmd)
}

func withMagento(
	cmd *cobra.Command,
	args []string,
) error {
	dir, err := cmd.Flags().GetString("dir")
	if err != nil {
		return err
	}

	runtimeName, err := cmd.Flags().GetString("runtime")
	if err != nil {
		return err
	}

	cfg, err := config.NewLoader(dir).Load()
	if err != nil {
		return fmt.Errorf("load project configuration: %w", err)
	}

	if !strings.EqualFold(strings.TrimSpace(cfg.Type), "magento2") {
		return fmt.Errorf(
			"Magento CLI is only available for magento2 projects (got %q)",
			cfg.Type,
		)
	}

	var rt workplaceruntime.Runtime

	switch strings.ToLower(strings.TrimSpace(runtimeName)) {
	case "docker":
		rt = workplaceruntime.NewDocker()

	case "apple-container":
		rt = workplaceruntime.NewApple()

	case "native":
		rt = workplaceruntime.NewNative()

	default:
		return fmt.Errorf(
			"unknown runtime %q; supported runtimes: docker, apple-container, native",
			runtimeName,
		)
	}

	return workplaceruntime.ExecuteMagento(
		cmd.Context(),
		rt,
		cfg,
		args,
	)
}
