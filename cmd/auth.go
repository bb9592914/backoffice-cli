package cmd

import (
	"errors"
	"fmt"
	"go-cli/internal/api"
	"go-cli/internal/container"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var authCmd = &cobra.Command{
	Use:   "auth [email]",
	Short: "Authenticate to the CLI with your credentials",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		email := args[0]

		fmt.Print("password: ")
		passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			fmt.Println("failed to read password:", err)
			return
		}

		authService := container.Get().AuthService()

		response, err := authService.Login(email, string(passwordBytes))
		if err != nil {
			handleError(err)
			return
		}

		data := response.Data
		fmt.Printf("%s\n", data.Message)
		fmt.Printf("User: %s (%s)\n", data.User.Name, data.User.Email)
		fmt.Printf("Roles: %v\n", data.Roles)
	},
}

func handleError(err error) {
	var valErr *api.ValidationError
	var apiErr *api.APIError
	var connErr *api.ConnectionError

	switch {
	case errors.As(err, &valErr):
		fmt.Print(valErr)
	case errors.As(err, &apiErr):
		if apiErr.StatusCode == 401 {
			fmt.Println("invalid email or password")
		} else {
			fmt.Println(apiErr)
		}
	case errors.As(err, &connErr):
		fmt.Println("server unavailable, please try again later")
	default:
		fmt.Println("error:", err)
	}
}

func init() {
	rootCmd.AddCommand(authCmd)
}
