package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/keycrate/keycrate-sdk/sdks/go"
)

func main() {
	fmt.Println("=== Keycrate – Simple Demo ===\n")

	client := keycrate.New(
	    "https://api.keycrate.dev",
	    "YOUR_APP_ID",
	)

	fmt.Print(" (1) Authenticate   (2) Register   → ")
	choice := readLine()

	if choice == "1" {
		fmt.Print("License key (or ENTER for username): ")
		key := readLine()

		var resp *keycrate.AuthResponse

		if key != "" {
			resp, _ = client.Authenticate(keycrate.AuthenticateOptions{
				License: key,
			})
		} else {
			fmt.Print("Username: ")
			username := readLine()
			fmt.Print("Password: ")
			password := readLine()

			resp, _ = client.Authenticate(keycrate.AuthenticateOptions{
				Username: username,
				Password: password,
			})
		}

		printResult(resp)
	} else if choice == "2" {
		fmt.Print("License key to bind: ")
		lic := readLine()
		fmt.Print("Username: ")
		user := readLine()
		fmt.Print("Password: ")
		pass := readLine()

		resp, _ := client.Register(keycrate.RegisterOptions{
			License:  lic,
			Username: user,
			Password: pass,
		})

		printResult(resp)
	} else {
		fmt.Println("Invalid choice – exiting.")
	}
}

func readLine() string {
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func printResult(resp *keycrate.AuthResponse) {
	status := "FAILED"
	color := "\x1b[31m" // red

	if resp.Success {
		status = "SUCCESS"
		color = "\x1b[32m" // green
	}

	reset := "\x1b[0m"
	fmt.Printf("\n%s%s: %s%s\n", color, status, resp.Message, reset)
}