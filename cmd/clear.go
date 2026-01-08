package cmd

import (
	"github.com/naoyafurudono/plug-nvim/internal/plugin"
	"github.com/spf13/cobra"
)

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "インストール済みのプラグインを削除",
	Long:  `インストール済みのプラグインを全て削除します。lockファイルは残ります。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return plugin.Clear()
	},
}

func init() {
	rootCmd.AddCommand(clearCmd)
}
