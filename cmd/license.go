package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

var licenseCmd = &cobra.Command{
	Use:   "license",
	Short: "Manage automatically loadable licenses",
}

var licenseListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the licenses that will be auto-loaded",

	RunE: func(cmd *cobra.Command, args []string) error {
		licenses, err := findLicenses()
		if err != nil {
			return err
		}

		for _, l := range licenses {
			fmt.Printf("%s will be loaded as default value for environment variable %s\n", l, licenseEnvVarKey(l))
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(licenseCmd)
	licenseCmd.AddCommand(licenseListCmd)
}

func findLicenses() ([]string, error) {
	homePath, err := os.UserHomeDir()
	if err != nil {
		return []string{}, err
	}

	return filepath.Glob(filepath.Join(homePath, ".shikari", "*.hclic"))
}

var unsafeLicenseKeyChars = regexp.MustCompile(`[^A-Za-z0-9_]`)

func licenseEnvVarKey(path string) string {
	licenseFilename := filepath.Base(path)
	licenseName := strings.TrimSuffix(licenseFilename, filepath.Ext(licenseFilename))
	unsafeName := strings.ToUpper(licenseName)
	safeName := unsafeLicenseKeyChars.ReplaceAllString(unsafeName, "_")
	return safeName + "_LICENSE"
}

func loadLicensesInto(envVars *[]string) error {
	licenses, err := findLicenses()
	if err != nil {
		return err
	}

	for _, license := range licenses {
		if err = loadLicenseInto(license, envVars); err != nil {
			return err
		}
	}

	return nil
}

func loadLicenseInto(path string, envVars *[]string) error {
	envVarKey := licenseEnvVarKey(path)

	if !slices.ContainsFunc(*envVars, func(v string) bool {
		return strings.HasPrefix(v, envVarKey+"=")
	}) {
		if _, err := os.Stat(path); err != nil {
			return err
		}

		license, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		trimmed := strings.TrimSpace(string(license))
		if trimmed == "" {
			fmt.Fprintf(os.Stderr, "Warning: ignoring empty license file %s\n", path)
			return nil
		}

		*envVars = append(*envVars, envVarKey+"="+trimmed)
	}
	return nil
}
