/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/linmjie/linvas-cli/account"
	"github.com/spf13/cobra"
)

// accountSwitchCmd represents the accountSwitch command
var accountSwitchCmd = &cobra.Command{
	Use:   "switch",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return fmt.Errorf("Expected 1 argument, got %v argument(s)", len(args))
		}

		ok := account.SetActiveAccount(args[0])
		if !ok {
			return fmt.Errorf("Account '%v' does not exist; cannot switch", args[0])
		}
		return nil
	},
}

func init() {
	accountCmd.AddCommand(accountSwitchCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// accountSwitchCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// accountSwitchCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
