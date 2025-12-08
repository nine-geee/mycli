package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize mycli configuration directory and default config file",
	Long: `Create ~/.mycli directory and a default config.json file.
Use this command to set up mycli for the first time.`,
	Run: func(cmd *cobra.Command, args []string) {

		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println("Error: cannot find user home directory:", err)
			return
		}

		// ~/.mycli
		dirPath := filepath.Join(home, ".mycli")

		// Create directory if not exists
		if _, err := os.Stat(dirPath); os.IsNotExist(err) {
			if cfg.Debug {
				fmt.Println("[DEBUG] Creating directory:", dirPath)
			}
			err := os.Mkdir(dirPath, 0o755)
			if err != nil {
				fmt.Println("Error: cannot create directory:", err)
				return
			}
			fmt.Println("Created directory:", dirPath)
		} else {
			fmt.Println("Directory already exists:", dirPath)
		}

		// ~/.mycli/config.json
		configFile := filepath.Join(dirPath, "config.json")

		defaultCfg := Config{
			Debug:  false,
			Output: "text",
		}

		// If config.json not exists → create it
		if _, err := os.Stat(configFile); os.IsNotExist(err) {
			data, _ := json.MarshalIndent(defaultCfg, "", "  ")

			if cfg.Debug {
				fmt.Println("[DEBUG] Writing default config to:", configFile)
			}

			err := os.WriteFile(configFile, data, 0o644)
			if err != nil {
				fmt.Println("Error: cannot write config.json:", err)
				return
			}

			fmt.Println("Created default config file:", configFile)
		} else {
			fmt.Println("Config file already exists:", configFile)
		}
	},
}