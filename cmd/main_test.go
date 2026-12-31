package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCLI(t *testing.T) {
	// Ignore any service configuration inherited from the test runner.
	for _, key := range []string{"CONFIG_FILE", "MIGRATE_DATABASE", "ECS_JSON_LOGGING"} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}

	for _, tt := range []struct {
		name    string
		args    []string
		env     map[string]string
		want    *options
		wantErr bool
	}{
		{
			name: "defaults",
			args: []string{"--config", "config.yaml"},
			want: &options{configFilePath: "config.yaml"},
		},
		{
			name: "existing single-dash flags",
			args: []string{"-config=old.yaml", "-migrate-database", "-ecs-json-logging"},
			want: &options{configFilePath: "old.yaml", migrate: true, ecsJSONLogging: true},
		},
		{
			name: "short aliases",
			args: []string{"-c", "short.yaml", "-m"},
			want: &options{configFilePath: "short.yaml", migrate: true},
		},
		{
			name: "environment only",
			env:  map[string]string{"CONFIG_FILE": "env.yaml", "ECS_JSON_LOGGING": "true"},
			want: &options{configFilePath: "env.yaml", ecsJSONLogging: true},
		},
		{
			name: "migration from environment",
			env:  map[string]string{"MIGRATE_DATABASE": "true"},
			args: []string{"--config", "config.yaml"},
			want: &options{configFilePath: "config.yaml", migrate: true},
		},
		{
			name: "flags override environment",
			env:  map[string]string{"CONFIG_FILE": "env.yaml", "MIGRATE_DATABASE": "true", "ECS_JSON_LOGGING": "true"},
			args: []string{"--config", "cli.yaml", "--migrate-database=false", "--ecs-json-logging=false"},
			want: &options{configFilePath: "cli.yaml"},
		},
		{name: "help", args: []string{"--help"}},
		{name: "short help", args: []string{"-h"}},
		{name: "missing config", wantErr: true},
		{name: "empty config", args: []string{"--config="}, wantErr: true},
		{name: "empty path in environment", env: map[string]string{"CONFIG_FILE": ""}, wantErr: true},
		{name: "unknown flag", args: []string{"-c", "config.yaml", "--unknown"}, wantErr: true},
		{name: "invalid switch", args: []string{"-c", "config.yaml", "--migrate-database=bad"}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			var got *options
			app := newApp(func(opts options) {
				require.Nil(t, got, "service started twice")
				got = &opts
			})
			var output bytes.Buffer
			app.Writer, app.ErrWriter = &output, &output
			err := app.Run(append([]string{"reg-payment-service"}, tt.args...))
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				if tt.want == nil {
					require.Contains(t, output.String(), "--config")
				}
			}
			require.Equal(t, tt.want, got)
		})
	}
}
