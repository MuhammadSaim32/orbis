/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/MuhammadSaim32/orbis/internals/ports"
	"github.com/spf13/cobra"
)

var portCmd = &cobra.Command{
	Use:   "ports",
	Short: "List active network ports",
	Long:  "List active TCP network ports and their connection details from the Linux kernel.",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		ports.ListPorts()
	},
}

func init() {
	// rootCmd.AddCommand(portCmd)

}
