/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/linmjie/linvas-cli/account"
	"github.com/spf13/cobra"
)

// accountAddCmd represents the accountAdd command
var accountAddCmd = &cobra.Command{
	Use:   "add",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var name string
		var token string
		var url string

		if len(args) < 1 {
			return fmt.Errorf("No name passed")
		}
		name = args[0]

		reader := bufio.NewReader(os.Stdin)
		if true {
			fmt.Print("token: ")
			bytes, err := reader.ReadString('\n')
			if err != nil {
				return err
			}
			token = strings.TrimSuffix(string(bytes), "\n")
		}

		if true {
			fmt.Print("url: ")
			bytes, err := reader.ReadString('\n')
			if err != nil {
				return err
			}
			url = strings.TrimSuffix(string(bytes), "\n")
		}

		account.Register(name, token, url)
		fmt.Println("Successfully created account")
		return nil
	},
}

func init() {
	accountCmd.AddCommand(accountAddCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// accountAddCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// accountAddCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
