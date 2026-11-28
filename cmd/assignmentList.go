/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/linmjie/linvas-cli/account"
	"github.com/linmjie/linvas-cli/canvas"
	"github.com/spf13/cobra"
)

// assignmentListCmd represents the assignmentList command
var assignmentListCmd = &cobra.Command{
	Use:   "list",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		acc, ok := account.GetActiveAccount()
		if !ok {
			return fmt.Errorf("No active account")
		}
		if len(args) != 1 {
			return fmt.Errorf("Expected 1 argument, got %v argument(s)", len(args))
		}
		assignments, err := canvas.GetAssignments(acc, args[0])
		if err != nil {
			return nil
		}

		for _, assignment := range assignments {
			fmt.Printf("id: %-15v assignment name: %-50v\n", assignment.Id, assignment.Name)
		}
		return nil
	},
}

func init() {
	assignmentCmd.AddCommand(assignmentListCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// assignmentListCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// assignmentListCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
