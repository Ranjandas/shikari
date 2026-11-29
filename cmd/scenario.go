/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/ranjandas/shikari/app/config"
	"github.com/ranjandas/shikari/app/scenario"
	"github.com/spf13/cobra"
)

var scenarioCmd = newScenarioCmd()

func newScenarioCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "scenario",
		Short: "List, pull, and resolve reusable scenarios from git repositories",
		Long: `List, pull, and resolve reusable scenarios from git repositories.

By default scenarios are fetched from the repository and ref configured in
~/.shikari/config.yaml (scenarios.repo / scenarios.ref, defaulting to
Ranjandas/shikari-scenarios@main). Enterprise or private git repositories
(HTTPS or SSH URLs) are supported via your local git credentials.

Scenario repository layout convention:
  - Place each scenario in scenarios/<name>/ (or <name>/ at repo root).
  - Include a Lima template named hashibox.yaml, <name>.yaml, lima.yaml,
    or a single *.yaml/*.yml file in the scenario directory.`,
	}

	c.AddCommand(
		newScenarioListCmd(),
		newScenarioPullCmd(),
		newScenarioPathCmd(),
	)

	return c
}

func newScenarioListCmd() *cobra.Command {
	var repo string
	var ref string
	var localOnly bool
	var output string

	c := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List available scenarios (remote repository or locally pulled)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if output != "table" && output != "json" {
				return fmt.Errorf("unknown output format %q, use table or json", output)
			}

			var items []scenario.Scenario
			var err error
			if localOnly {
				storeDir, err := scenario.StoreDir()
				if err != nil {
					return err
				}
				items, err = scenario.ListLocal(storeDir)
				if err != nil {
					return err
				}
			} else {
				cfg := configFromCmd(cmd)
				r, rf := resolveRepoAndRef(cfg, repo, ref)
				items, err = scenario.ListRemote(cmd.Context(), r, rf)
				if err != nil {
					return err
				}
			}

			return printScenarios(cmd.OutOrStdout(), items, localOnly, output)
		},
	}

	c.Flags().StringVar(&repo, "repo", "", "scenario git repository (owner/repo, HTTPS, SSH, or local path)")
	c.Flags().StringVar(&ref, "ref", "", "git branch, tag, or commit ref")
	c.Flags().BoolVar(&localOnly, "local", false, "list scenarios already pulled into ~/.shikari/scenarios")
	c.Flags().StringVarP(&output, "output", "o", "table", "output format: table or json")
	_ = c.RegisterFlagCompletionFunc("output", completeListOutput)

	return c
}

func newScenarioPullCmd() *cobra.Command {
	var repo string
	var ref string
	var force bool

	c := &cobra.Command{
		Use:   "pull <name>[@<ref>]",
		Short: "Pull a scenario into ~/.shikari/scenarios",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, specRef, err := scenario.ParseSpec(args[0])
			if err != nil {
				return err
			}

			cfg := configFromCmd(cmd)
			r, rf := resolveRepoAndRef(cfg, repo, ref)
			pinRef := false
			if specRef != "" {
				rf = specRef
				pinRef = true
			}

			storeDir, err := scenario.StoreDir()
			if err != nil {
				return err
			}

			pulled, err := scenario.Pull(cmd.Context(), storeDir, r, name, rf, pinRef, force)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Pulled scenario %s (%s@%s) -> %s\n", pulled.Name, pulled.Repo, pulled.Ref, pulled.TemplatePath)
			return nil
		},
	}

	c.Flags().StringVar(&repo, "repo", "", "scenario git repository (owner/repo, HTTPS, SSH, or local path)")
	c.Flags().StringVar(&ref, "ref", "", "git branch, tag, or commit ref")
	c.Flags().BoolVarP(&force, "force", "f", false, "overwrite an already pulled scenario")

	return c
}

func newScenarioPathCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "path <name>[@<ref>]",
		Short: "Print the local template path of a pulled scenario",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, specRef, err := scenario.ParseSpec(args[0])
			if err != nil {
				return err
			}
			storeDir, err := scenario.StoreDir()
			if err != nil {
				return err
			}
			s, err := scenario.ResolveLocal(storeDir, scenario.CacheKey(name, specRef))
			if err != nil {
				return fmt.Errorf("scenario %q is not pulled locally; run: shikari scenario pull %s", args[0], args[0])
			}
			fmt.Fprintln(cmd.OutOrStdout(), s.TemplatePath)
			return nil
		},
	}

	return c
}

func resolveRepoAndRef(cfg config.Config, flagRepo, flagRef string) (string, string) {
	r := cfg.Scenarios.Repo
	if flagRepo != "" {
		r = flagRepo
	}
	rf := cfg.Scenarios.Ref
	if flagRef != "" {
		rf = flagRef
	}
	return r, rf
}

// resolveScenarioTemplate returns the local Lima template path for spec
// ("<name>[@<ref>]"), pulling it automatically from the configured repo if it
// is not yet cached locally.
func resolveScenarioTemplate(ctx context.Context, cfg config.Config, spec string) (string, error) {
	name, specRef, err := scenario.ParseSpec(spec)
	if err != nil {
		return "", err
	}

	storeDir, err := scenario.StoreDir()
	if err != nil {
		return "", err
	}

	key := scenario.CacheKey(name, specRef)
	if cached, err := scenario.ResolveLocal(storeDir, key); err == nil {
		return cached.TemplatePath, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	ref := cfg.Scenarios.Ref
	pinRef := false
	if specRef != "" {
		ref = specRef
		pinRef = true
	}

	pulled, err := scenario.Pull(ctx, storeDir, cfg.Scenarios.Repo, name, ref, pinRef, false)
	if err != nil {
		return "", err
	}
	return pulled.TemplatePath, nil
}

func printScenarios(out io.Writer, items []scenario.Scenario, local bool, output string) error {
	if output == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(items)
	}

	w := tabwriter.NewWriter(out, 4, 8, 4, ' ', 0)
	if local {
		fmt.Fprintln(w, "SCENARIO\tTEMPLATE\tREF\tREPO\tPATH")
		for _, s := range items {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", s.Name, s.TemplateFile, s.Ref, s.Repo, s.TemplatePath)
		}
	} else {
		fmt.Fprintln(w, "SCENARIO\tTEMPLATE\tSOURCE\tREF")
		for _, s := range items {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", s.Name, s.TemplateFile, s.SourcePath, s.Ref)
		}
	}
	return w.Flush()
}

func init() {
	rootCmd.AddCommand(scenarioCmd)
}
