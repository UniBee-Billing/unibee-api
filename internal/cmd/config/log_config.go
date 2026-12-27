package config

import "fmt"

// Only log an allowlisted summary; never format the configuration object.
func printConfigStartupSummary() {
	fmt.Printf("Configuration loaded for env=%s mode=%s\n", GetConfigInstance().Env, GetConfigInstance().Mode)
}

func printNacosConfigLoadResult(err error) {
	if err != nil {
		// YAML errors can contain configuration values; keep only the error type.
		fmt.Printf("Nacos configuration load failed (error_type=%T)\n", err)
		return
	}
	fmt.Println("Nacos configuration loaded")
}
