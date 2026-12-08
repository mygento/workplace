package runtime

import (
	"reflect"
	"testing"

	"github.com/mygento/workplace/internal/config"
)

func TestDockerMagentoCommandArgs(t *testing.T) {
	tests := []struct {
		name        string
		cfg         config.Config
		args        []string
		expected    []string
		expectError bool
	}{
		{
			name: "default container name",
			cfg: config.Config{
				Name: "zigzag",
				Type: "magento2",
				Services: map[string]config.Service{
					"php": {},
				},
			},
			args: []string{"cache:flush"},
			expected: []string{
				"exec",
				"-i",
				"-w",
				"/var/www/magento2",
				"zigzag-php-1",
				"php",
				"bin/magento2",
				"cache:flush",
			},
		},
		{
			name: "custom container name",
			cfg: config.Config{
				Name: "zigzag",
				Type: "magento2",
				Services: map[string]config.Service{
					"php": {
						ContainerName: "custom-php",
					},
				},
			},
			args: []string{"setup:upgrade"},
			expected: []string{
				"exec",
				"-i",
				"-w",
				"/var/www/magento2",
				"custom-php",
				"php",
				"bin/magento2",
				"setup:upgrade",
			},
		},
		{
			name: "multiple arguments",
			cfg: config.Config{
				Name: "zigzag",
				Type: "magento2",
				Services: map[string]config.Service{
					"php": {},
				},
			},
			args: []string{
				"cache:clean",
				"--",
				"frontend",
			},
			expected: []string{
				"exec",
				"-i",
				"-w",
				"/var/www/magento2",
				"zigzag-php-1",
				"php",
				"bin/magento2",
				"cache:clean",
				"--",
				"frontend",
			},
		},
		{
			name: "unsupported project type",
			cfg: config.Config{
				Name: "my-project",
				Type: "symfony",
				Services: map[string]config.Service{
					"php": {},
				},
			},
			expectError: true,
		},
		{
			name: "missing PHP service",
			cfg: config.Config{
				Name:     "zigzag",
				Type:     "magento2",
				Services: map[string]config.Service{},
			},
			expectError: true,
		},
		{
			name: "missing project name",
			cfg: config.Config{
				Type: "magento2",
				Services: map[string]config.Service{
					"php": {},
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := dockerMagentoCommandArgs(
				tt.cfg,
				tt.args,
			)

			if tt.expectError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf(
					"expected:\n%v\ngot:\n%v",
					tt.expected,
					actual,
				)
			}
		})
	}
}
