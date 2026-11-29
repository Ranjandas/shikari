/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ranjandas/shikari/app/config"
	"github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

type configCtxKey struct{}

var configFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "shikari",
	Short: "Shikari - The professional guide!",
	Long: `Shikari - The professional guide!

Shikari helps you spin up VMs (using lima) aimed at setting up distributed
clusters. Primarily aimed at Nomad and Consul clusters.`,
	// Errors are printed by cobra, the usage is only useful for flag errors
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(configFile)
		if err != nil {
			return err
		}

		lima.SetConfigParallelism(cfg.Parallelism)
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		cmd.SetContext(context.WithValue(ctx, configCtxKey{}, cfg))
		return nil
	},
}

func configFromCmd(cmd *cobra.Command) config.Config {
	if cmd != nil && cmd.Context() != nil {
		if cfg, ok := cmd.Context().Value(configCtxKey{}).(config.Config); ok {
			return cfg
		}
	}
	cfg, err := config.Load(configFile)
	if err != nil {
		return config.Default()
	}
	return cfg
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := rootCmd.ExecuteContext(ctx)
	if err != nil {
		os.Exit(exitCode(err))
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "config file (default is ~/.shikari/config.yaml)")
}
