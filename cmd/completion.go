package cmd

import (
	"sort"
	"strings"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

func completeClusterNames(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	instances, err := lima.ListInstances()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	seen := map[string]struct{}{}
	var clusters []string
	for _, vm := range lima.FilterShikariInstances(instances) {
		name := vm.ClusterName()
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		if strings.HasPrefix(name, toComplete) {
			clusters = append(clusters, name)
		}
	}
	sort.Strings(clusters)
	return clusters, cobra.ShellCompDirectiveNoFileComp
}

func completeClusterInstances(serversOnly bool) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		clusterName, _ := cmd.Flags().GetString("name")
		if clusterName == "" {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		instances, err := lima.GetClusterInstances(clusterName)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		if serversOnly {
			instances = lima.GetServerInstances(instances)
		}

		prefix := clusterName + "-"
		var names []string
		for _, vm := range instances {
			short := strings.TrimPrefix(vm.Name, prefix)
			if strings.HasPrefix(short, toComplete) || strings.HasPrefix(vm.Name, toComplete) {
				if strings.HasPrefix(toComplete, prefix) {
					names = append(names, vm.Name)
				} else {
					names = append(names, short)
				}
			}
		}
		sort.Strings(names)
		return names, cobra.ShellCompDirectiveNoFileComp
	}
}

func completeRunningVMs(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	instances, err := lima.ListInstances()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for _, vm := range lima.GetInstancesByStatus(instances, "running") {
		if strings.HasPrefix(vm.Name, toComplete) {
			names = append(names, vm.Name)
		}
	}
	sort.Strings(names)
	return names, cobra.ShellCompDirectiveNoFileComp
}

func completeEnvProducts(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	prefix := ""
	current := toComplete
	used := map[string]bool{}
	if idx := strings.LastIndex(toComplete, ","); idx >= 0 {
		prefix = toComplete[:idx+1]
		current = toComplete[idx+1:]
		for _, p := range strings.Split(toComplete[:idx], ",") {
			used[p] = true
		}
	}

	var suggestions []string
	for _, p := range validProducts {
		if used[p] {
			continue
		}
		if strings.HasPrefix(p, current) {
			suggestions = append(suggestions, prefix+p)
		}
	}
	return suggestions, cobra.ShellCompDirectiveNoFileComp
}

func completeShellArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	if cmd != nil {
		if clusterName, _ := cmd.Flags().GetString("name"); clusterName != "" {
			instances, err := lima.GetClusterInstances(clusterName)
			if err != nil {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			prefix := clusterName + "-"
			var names []string
			for _, vm := range lima.GetInstancesByStatus(instances, "running") {
				short := strings.TrimPrefix(vm.Name, prefix)
				if strings.HasPrefix(short, toComplete) {
					names = append(names, short)
				}
			}
			sort.Strings(names)
			return names, cobra.ShellCompDirectiveNoFileComp
		}
	}

	return completeRunningVMs(cmd, args, toComplete)
}

func completeEnvShell(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var out []string
	for _, s := range validShells {
		if strings.HasPrefix(s, toComplete) {
			out = append(out, s)
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}

func completeListOutput(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var out []string
	for _, fmtName := range []string{"table", "json"} {
		if strings.HasPrefix(fmtName, toComplete) {
			out = append(out, fmtName)
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}
