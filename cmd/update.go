package cmd

import (
	"github.com/naoyafurudono/plug-nvim/internal/plugin"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "プラグインを最新版に更新",
	Long: `設定ファイルに記載されたプラグインを最新版に更新し、lockファイルも更新します。

未インストールのプラグインは自動的にインストールされます。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return plugin.UpdateAll()
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
