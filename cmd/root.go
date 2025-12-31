package cmd

import (
	"fmt"
	"os"

	"github.com/ekreke/shipflow/internal/config/global"
	"github.com/spf13/cobra"
)

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Printf(`Error: %v\n`, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:     "shipflow",
	Aliases: []string{"sf"},
	Short:   "A toolchain to help you ship your ideas faster",
	Long:    `A toolchain to help you ship your ideas faster`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return global.InitGlobalConfig(cmd, args)
	},
}

func init() {
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "display verbose output")
}
