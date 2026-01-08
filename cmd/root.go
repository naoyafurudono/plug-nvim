package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "plug-nvim",
	Short: "nvimのための軽量なプラグインマネージャ",
	Long: `plug-nvim は nvim のための軽量なプラグインマネージャです。

Git リポジトリのURLが改行区切りで書かれた設定ファイルをもとに、
ローカルにnvimパッケージをインストールしたり、最新に同期したりします。`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
