/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/linmjie/linvas-cli/account"
	"github.com/spf13/cobra"
)

// accountListCmd represents the accountList command
var accountListCmd = &cobra.Command{
	Use:   "list",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Accounts:")
		fmt.Printf("%-10v %-10v %v\n", "name", "active?", "url")
		for name, acc := range account.Registry {
			isActiveString := "(inactive)"
			defaultName, ok := account.GetActiveAccount()
			if ok && acc.Name == defaultName {
				isActiveString = "(active)"
			}
			fmt.Printf("%-10v %-10v %v\n", name, isActiveString, acc.Url)
		}
		return nil
	},
}

func init() {
	accountCmd.AddCommand(accountListCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// accountListCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// accountListCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
