package cmd

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestNameFlag(t *testing.T) {
	for _, tt := range []struct {
		cmd      *cobra.Command
		required bool
	}{
		{createCmd, true}, {destroyCmd, true}, {envCmd, true}, {execCmd, true},
		{scaleCmd, true}, {startCmd, true}, {stopCmd, true}, {listCmd, false},
	} {
		flag := tt.cmd.Flags().Lookup("name")
		if flag == nil || flag.Shorthand != "n" {
			t.Errorf("%s: no --name/-n flag", tt.cmd.Name())
			continue
		}

		_, required := flag.Annotations[cobra.BashCompOneRequiredFlag]
		if required != tt.required {
			t.Errorf("%s: --name required = %v, want %v", tt.cmd.Name(), required, tt.required)
		}
	}
}

func TestEnvFlagPreservesCommas(t *testing.T) {
	for _, c := range []*cobra.Command{createCmd, scaleCmd} {
		orig := cluster.EnvVars
		t.Cleanup(func() { cluster.EnvVars = orig })

		cluster.EnvVars = nil
		if err := c.Flags().Set("env", "TAGS=a,b,c"); err != nil {
			t.Fatalf("%s: Set(--env) = %v", c.Name(), err)
		}
		if err := c.Flags().Set("env", "OTHER=x,y"); err != nil {
			t.Fatalf("%s: Set(--env) = %v", c.Name(), err)
		}

		want := []string{"TAGS=a,b,c", "OTHER=x,y"}
		if !reflect.DeepEqual(cluster.EnvVars, want) {
			t.Errorf("%s: EnvVars = %#v, want %#v", c.Name(), cluster.EnvVars, want)
		}
	}
}
