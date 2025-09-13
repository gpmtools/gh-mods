/*
Copyright © 2025 Prad N i@prad.nu
*/
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	printPath            bool
	cachedModsConfigPath string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "mods",
	Short: "GitHub CLI extension for running mods with repo-level configuration",
	Long: `gh-mods is a GitHub CLI extension that runs the charmbracelet/mods CLI tool
	with configuration from your repository's .github/mods.yml file. Each repository
	can have its own mods configuration to customize the behavior.

	Usage:
  	gh mods [arguments]`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		// Get the mods config path
		modsConfigPath, err := getModsConfigPath(cmd)
		if err != nil {
			cmd.PrintErr(err)
			return
		}

		// If print-path flag is set, just print the path and return
		if printPath {
			cmd.Println(modsConfigPath)
			return
		}

		// Create the mods command with the config
		// Note: mods doesn't have a direct config file flag, so we set the MODS_CONFIG env var
		// or use the config path in another way depending on how mods should be configured
		modsCmd := exec.Command("mods", args...)

		// Set the MODS_CONFIG environment variable to point to our config
		modsCmd.Env = append(os.Environ(), fmt.Sprintf("MODS_CONFIG=%s", modsConfigPath))

		// Set up pipes for stdin, stdout, and stderr
		modsCmd.Stdin = os.Stdin
		modsCmd.Stdout = os.Stdout
		modsCmd.Stderr = os.Stderr

		// Run the mods command
		err = modsCmd.Run()
		if err != nil {
			cmd.PrintErrf("Error executing mods: %v\n", err)
			// If the command fails with a specific exit code, propagate it
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			os.Exit(1)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVarP(&printPath, "print-path", "p", false, "Print the path to the mods config file instead of executing mods")
}

// getModsConfigPath gets the mods config path with caching for better performance
func getModsConfigPath(cmd *cobra.Command) (string, error) {
	// Return cached path if available
	if cachedModsConfigPath != "" {
		// Verify the file still exists
		if _, err := os.Stat(cachedModsConfigPath); err == nil {
			return cachedModsConfigPath, nil
		}
	}

	// Get current working directory to find the repo root
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %w", err)
	}

	// Find the git repo root by looking for .git directory
	repoRoot := findGitRoot(cwd)
	if repoRoot == "" {
		return "", fmt.Errorf("gh-mods: not in a git repository")
	}

	// Construct path to .github/mods.yml in the current repo
	modsConfigPath := filepath.Join(repoRoot, ".github", "mods.yml")

	// Check if the mods config exists
	if _, err := os.Stat(modsConfigPath); os.IsNotExist(err) {
		return "", fmt.Errorf("mods.yml not found at %s - please create .github/mods.yml in your repository", modsConfigPath)
	}

	// Cache the path for future use
	cachedModsConfigPath = modsConfigPath
	return modsConfigPath, nil
}

// findGitRoot walks up the directory tree to find the .git directory
func findGitRoot(startPath string) string {
	currentPath := startPath
	for {
		gitPath := filepath.Join(currentPath, ".git")
		if info, err := os.Stat(gitPath); err == nil && info.IsDir() {
			return currentPath
		}

		parent := filepath.Dir(currentPath)
		if parent == currentPath {
			// Reached root of filesystem
			return ""
		}
		currentPath = parent
	}
}

func main() {
	Execute()
}
