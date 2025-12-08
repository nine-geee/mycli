package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// app config
type Config struct{
	Debug bool `json:"debug"`
	Output string `json:"output"`
}

var cfg = Config{
	Debug: false,
	Output: "text",
}

var configPath string 

var debugFlag bool
var outputFlag string

func initConfig(cmd *cobra.Command) error {
	cfg = Config{
		Debug: false,
		Output: "text",
	}

	// flag > env > default
	path := configPath

	if path == ""{
		if envPath, ok := os.LookupEnv("MYCLI_CONFIG"); ok && envPath != ""{
			path = envPath
		}
	}

	if path == ""{
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, ".mycli", "config.json")
		}
	}

	if path != "" {
		if data, err := os.ReadFile(path); err == nil{
			var fileCfg Config
			if err := json.Unmarshal(data, &fileCfg); err != nil{
				return fmt.Errorf("parse config file %s: %w", path, err)
			}

			mergeConfig(&cfg, fileCfg)
		}
	}

	if v, ok := os.LookupEnv("MYCLI_DEBUG"); ok{
		if v == "1" || strings.EqualFold(v, "true"){
			cfg.Debug = true
		}
	}

	if v, ok := os.LookupEnv("MYCLI_OUTPUT"); ok && v != "" {
		cfg.Output = v
	}

	flags := cmd.Flags()

	if flags.Changed("debug") {
		cfg.Debug = debugFlag
	}
	if flags.Changed("output") && outputFlag != "" {
		cfg.Output = outputFlag
	}

	return nil
}

func mergeConfig(base *Config, other Config){
	if other.Debug{
		base.Debug = true
	}

	if other.Output != "" {
		base.Output = other.Output
	}
}