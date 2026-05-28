package cmd

import (
	"fmt"
	"go-cli/internal/container"

	"github.com/spf13/cobra"
)

var brandCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new brand",
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		description, _ := cmd.Flags().GetString("description")

		if name == "" {
			fmt.Println("--name flag is required")
			return
		}

		brandService := container.Get().BrandService()

		if err := brandService.Create(name, description); err != nil {
			handleError(err)
			return
		}

		fmt.Printf("Brand %q with description %q created successfully\n", name, description)
	},
}

func init() {
	brandCreateCmd.Flags().String("name", "", "Brand name (required)")
	brandCreateCmd.Flags().String("description", "", "Brand description")
	brandCreateCmd.MarkFlagRequired("name")
	brandCmd.AddCommand(brandCreateCmd)
}
