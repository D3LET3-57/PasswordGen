package cmd

import (
	"fmt"
	"math/rand"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(generateCmd)

	// Define flags for the generate command
	generateCmd.Flags().IntP("length", "l", 12, "Length of the password")
	generateCmd.Flags().BoolP("digit", "d", false, "Include digits")
	generateCmd.Flags().BoolP("special", "s", false, "Include special characters")
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate a password",
	Long: `This command generates a secure password.
	For example:
	passwordGen generate -l 16 -d -s`,
	Run: generatePass,
}

func generatePass(cmd *cobra.Command, args []string) {
	// Password generation logic goes here
	length, _ := cmd.Flags().GetInt("length")
	isDigit, _ := cmd.Flags().GetBool("digit")
	isSpecialChars, _ := cmd.Flags().GetBool("special")

	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if isDigit {
		charset += "0123456789"
	}
	if isSpecialChars {
		charset += "!@#$%^&*()-+"
	}

	// Generate password using the selected charset and length
	password := make([]byte, length)
	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}
	fmt.Println("Generated password:")
	fmt.Println(string(password))

}
