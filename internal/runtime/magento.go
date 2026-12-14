package runtime

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mygento/workplace/internal/config"
)

// MagentoRunner represents a runtime capable of executing Magento CLI.
type MagentoRunner interface {
	Magento(
		ctx context.Context,
		cfg config.Config,
		args []string,
	) error
}

// dockerMagentoCommandArgs builds the Docker exec arguments for Magento CLI.
func dockerMagentoCommandArgs(
	cfg config.Config,
	args []string,
) ([]string, error) {
	if !strings.EqualFold(strings.TrimSpace(cfg.Type), "magento2") {
		return nil, fmt.Errorf(
			"Magento CLI is only available for magento2 projects (got %q)",
			cfg.Type,
		)
	}

	containerName, err := dockerPHPContainerName(cfg)
	if err != nil {
		return nil, err
	}

	workdir := filepath.Join("/var/www", "magento2")

	commandArgs := []string{
		"exec",
		"-i",
		"-w",
		workdir,
		containerName,
		"php",
		"bin/magento2",
	}

	return append(commandArgs, args...), nil
}

// Magento executes Magento CLI inside an existing PHP container.
// It does not start or recreate containers.
func (r *DockerRuntime) Magento(
	ctx context.Context,
	cfg config.Config,
	args []string,
) error {
	commandArgs, err := dockerMagentoCommandArgs(cfg, args)
	if err != nil {
		return err
	}

	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker CLI not found: %w", err)
	}

	if verbose {
		fmt.Fprintf(
			os.Stderr,
			"+ docker %s\n",
			strings.Join(commandArgs, " "),
		)
	}

	cmd := exec.CommandContext(
		ctx,
		"docker",
		commandArgs...,
	)

	cmd.Env = userCommandEnvironment()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf(
			"execute Magento CLI in container: %w",
			err,
		)
	}

	return nil
}

// ExecuteMagento executes Magento CLI using the selected runtime.
func ExecuteMagento(
	ctx context.Context,
	runtime Runtime,
	cfg config.Config,
	args []string,
) error {
	runner, ok := runtime.(MagentoRunner)
	if !ok {
		return fmt.Errorf(
			"Magento CLI execution is not supported by this runtime",
		)
	}

	return runner.Magento(ctx, cfg, args)
}
