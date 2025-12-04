package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

func main() {
	var barFlag bool

	rootCmd := &cobra.Command{
		Use:   "foo",
		Short: "A CLI that wraps the connect script",
		// Allow arbitrary args after "--"
		Args: cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			// Build the command arguments for connect
			var connectArgs []string

			// Add --bar if the flag was set
			if barFlag {
				connectArgs = append(connectArgs, "--bar")
			}

			// If there are args after "--", add them with the "--" separator
			if len(args) > 0 {
				connectArgs = append(connectArgs, "--")
				connectArgs = append(connectArgs, args...)
			}

			// Execute the connect script
			connectCmd := exec.Command("./connect", connectArgs...)
			connectCmd.Stdout = os.Stdout
			connectCmd.Stderr = os.Stderr
			connectCmd.Stdin = os.Stdin

			err := connectCmd.Run()
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					os.Exit(exitErr.ExitCode())
				}
				fmt.Fprintf(os.Stderr, "Error executing connect: %v\n", err)
				os.Exit(1)
			}
		},
	}

	rootCmd.Flags().BoolVar(&barFlag, "bar", false, "Pass --bar to connect script")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
