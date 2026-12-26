/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/MuhammadSaim32/orbis/internals/devices"
	"github.com/spf13/cobra"
)

var deviceCmd = &cobra.Command{
	Use:   "device",
	Short: "List available storage devices",
	Long:  "List information about available Linux and Windows disks, including their names, vendors, models, and sizes.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return devices.ListDisk()
	},
}

func init() {
	rootCmd.AddCommand(deviceCmd)

}
