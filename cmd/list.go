package cmd

import (
	"fmt"

	"github.com/naoyafurudono/plug-nvim/internal/plugin"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "インストール済みのプラグインを一覧表示",
	Long:  `インストール済みのプラグインを一覧表示します。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		plugins, err := plugin.List()
		if err != nil {
			return err
		}

		if len(plugins) == 0 {
			fmt.Println("No plugins installed")
			return nil
		}

		for _, p := range plugins {
			fmt.Println(p)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
