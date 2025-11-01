package main

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/keycrate/keycrate-sdk/sdks/go"
)

func main() {
	fmt.Println("=== Keycrate – Full Demo ===\n")

	// Get real HWID
	hwid := getHWID()
	fmt.Printf("Your HWID: %s\n\n", hwid)

	client := keycrate.New(
	    "https://api.keycrate.dev",
	    "YOUR_APP_ID",
	)

	// Login
	loggedIn, licenseKey := login(client, hwid)
	if !loggedIn {
		fmt.Println("\nAccess denied – goodbye.")
		return
	}

	fmt.Println("\nWelcome! You have access.\n")

	// Post-login menu
	for {
		fmt.Print("Type 'register' or 'exit': ")
		cmd := strings.ToLower(readLine())

		if cmd == "exit" {
			fmt.Println("Bye!")
			break
		} else if cmd == "register" {
			register(client, licenseKey)
			break
		} else {
			fmt.Println("Invalid command.")
		}
	}
}

func login(client *keycrate.Client, hwid string) (bool, string) {
	fmt.Println("=== Login ===")
	fmt.Print("License key (press ENTER for username/password): ")
	key := readLine()

	var resp *keycrate.AuthResponse

	if key != "" {
		resp, _ = client.Authenticate(keycrate.AuthenticateOptions{
			License: key,
			HWID:    hwid,
		})
	} else {
		fmt.Print("Username: ")
		username := readLine()
		fmt.Print("Password: ")
		password := readLine()

		if username == "" || password == "" {
			fmt.Println("Both fields required.")
			return false, ""
		}

		resp, _ = client.Authenticate(keycrate.AuthenticateOptions{
			Username: username,
			Password: password,
			HWID:     hwid,
		})
	}

	if !resp.Success {
		printError(resp.Message, resp.Data)
		return false, ""
	}

	fmt.Println("\nLogin successful!\n")

	licenseKey := ""
	if key, ok := resp.Data["key"].(string); ok {
		licenseKey = key
	}

	return true, licenseKey
}

func register(client *keycrate.Client, license string) {
	fmt.Println("\n=== Register Username & Password ===")
	fmt.Print("Username: ")
	username := readLine()
	fmt.Print("Password: ")
	password := readLine()

	if username == "" || password == "" {
		fmt.Println("Can't be empty.")
		return
	}

	resp, _ := client.Register(keycrate.RegisterOptions{
		License:  license,
		Username: username,
		Password: password,
	})

	status := "FAILED"
	color := "\x1b[31m" // red

	if resp.Success {
		status = "SUCCESS"
		color = "\x1b[32m" // green
	}

	reset := "\x1b[0m"
	fmt.Printf("\n%s%s: %s%s\n", color, status, resp.Message, reset)
}

func printError(msg string, data map[string]interface{}) {
	fmt.Printf("\x1b[31mAuthentication failed: %s\x1b[0m\n", msg)

	switch msg {
	case "LICENSE_NOT_FOUND":
		fmt.Println("License key not found – double-check it.")

	case "INVALID_USERNAME_OR_PASSWORD":
		fmt.Println("Wrong username or password.")

	case "LICENSE_NOT_ACTIVE":
		fmt.Println("License is not active – contact support.")

	case "DEVICE_ALREADY_REGISTERED_WITH_OTHER_LICENSE":
		fmt.Println("This device is already bound to another license.")

	case "LICENSE_EXPIRED":
		if expiresAt, ok := data["expires_at"].(string); ok {
			if t, err := time.Parse(time.RFC3339, expiresAt); err == nil {
				fmt.Printf("License expired on: %s UTC\n", t.Format("2006-01-02 15:04:05"))
			} else {
				fmt.Println("License has expired (invalid date format).")
			}
		} else {
			fmt.Println("License has expired.")
		}

	case "HWID_MISMATCH":
		fmt.Println("HWID does not match the registered device.")
		if reset, ok := data["hwid_reset_allowed"].(bool); ok && reset {
			if lastStr, ok := data["last_hwid_reset_at"].(string); ok {
				if cd, ok := data["hwid_reset_cooldown"].(float64); ok {
					if lastDt, err := time.Parse(time.RFC3339, lastStr); err == nil {
						elapsed := time.Since(lastDt).Seconds()
						left := int(cd) - int(elapsed)
						if left > 0 {
							fmt.Printf("Reset available in %d seconds.\n", left)
						} else {
							fmt.Println("HWID reset is now available.")
						}
					} else {
						fmt.Println("Try resetting HWID (invalid timestamp).")
					}
				} else {
					fmt.Println("Try resetting HWID.")
				}
			} else {
				fmt.Println("Try resetting HWID.")
			}
		} else {
			fmt.Println("HWID reset not allowed.")
		}

	default:
		fmt.Printf("Unexpected error: %s. Contact support.\n", msg)
	}
}

func getHWID() string {
	switch runtime.GOOS {
	case "windows":
		return getHWIDWindows()
	case "darwin":
		return getHWIDMac()
	case "linux":
		return getHWIDLinux()
	default:
		return "unsupported-platform"
	}
}

func getHWIDWindows() string {
	var parts []string

	// CPU ID
	if cpuID := runCommand("wmic", "cpu", "get", "ProcessorId", "/format:list"); cpuID != "" {
		if line := extractWMICValue(cpuID, "ProcessorId"); line != "" {
			parts = append(parts, line)
		}
	}

	// BIOS Serial
	if biosSerial := runCommand("wmic", "bios", "get", "SerialNumber", "/format:list"); biosSerial != "" {
		if line := extractWMICValue(biosSerial, "SerialNumber"); line != "" {
			parts = append(parts, line)
		}
	}

	combined := strings.Join(parts, "|")
	hash := sha256.Sum256([]byte(combined))
	return fmt.Sprintf("%x", hash)[:16]
}

func getHWIDMac() string {
	var parts []string

	output := runCommand("system_profiler", "SPHardwareDataType")
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "Serial Number") {
			fields := strings.Split(line, ":")
			if len(fields) > 1 {
				parts = append(parts, strings.TrimSpace(fields[1]))
			}
		}
	}

	combined := strings.Join(parts, "|")
	hash := sha256.Sum256([]byte(combined))
	return fmt.Sprintf("%x", hash)[:16]
}

func getHWIDLinux() string {
	var parts []string

	// Machine ID
	if machineID := runCommand("cat", "/etc/machine-id"); machineID != "" {
		parts = append(parts, strings.TrimSpace(machineID))
	}

	combined := strings.Join(parts, "|")
	hash := sha256.Sum256([]byte(combined))
	return fmt.Sprintf("%x", hash)[:16]
}

func runCommand(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(output)
}

func extractWMICValue(output, key string) string {
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, key+"=") {
			value := strings.TrimPrefix(line, key+"=")
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func readLine() string {
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}