package cmd

import (
	"github.com/naoyafurudono/plug-nvim/internal/plugin"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "設定ファイルに記載されたプラグインをインストール",
	Long: `設定ファイル (~/.config/plug-nvim/plugins.txt) に記載されたプラグインをインストールします。

lockファイルに記録されたコミットがあればそのバージョンを使用します。
新規プラグインは最新版をインストールし、lockファイルに追記します。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return plugin.InstallAll()
	},
}

func init() {
	rootCmd.AddCommand(installCmd)
}
