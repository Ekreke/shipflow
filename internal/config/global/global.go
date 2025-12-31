package global

import "github.com/spf13/cobra"

var (
	// Global global config
	Global *Config
)

type Config struct {
}

func InitGlobalConfig(cmd *cobra.Command, args []string) error {
	return nil
}
