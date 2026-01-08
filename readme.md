# plug-nvim

nvimのための軽量なプラグインマネージャ

## インストール

```bash
go install github.com/naoyafurudono/plug-nvim@latest
```

## 使い方

### 設定ファイルを作成

`~/.config/plug-nvim/plugins.txt` にGitリポジトリのURLを改行区切りで記載します。

```
https://github.com/tpope/vim-sensible
https://github.com/nvim-treesitter/nvim-treesitter
```

`#` で始まる行はコメントとして無視されます。

### コマンド

```bash
# プラグインをインストール
plug-nvim install

# プラグインを最新版に更新（lockファイルも更新）
plug-nvim update

# インストール済みプラグインを一覧表示
plug-nvim list

# インストール済みプラグインを削除（lockファイルは残る）
plug-nvim clear
```

## ファイル

| パス | 説明 |
|-----|------|
| `~/.config/plug-nvim/plugins.txt` | プラグインリスト |
| `~/.config/plug-nvim/plugins.lock` | lockファイル（コミットハッシュを記録） |
| `~/.local/share/nvim/site/pack/plug-nvim/start/` | プラグインのインストール先 |

## lockファイル

- `install` はlockファイルに記録されたコミットでインストールします
- 新規プラグインは最新版をインストールし、lockファイルに追記します
- `update` は全プラグインを最新版に更新し、lockファイルも更新します

lockファイルをバージョン管理することで、環境を再現できます。
