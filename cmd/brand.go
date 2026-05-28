package cmd

import "github.com/spf13/cobra"

var brandCmd = &cobra.Command{
	Use:   "brand",
	Short: "Manage brands",
}

func init() {
	rootCmd.AddCommand(brandCmd)
}
