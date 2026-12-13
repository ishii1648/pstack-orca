# pstack-orca

## 前提条件

- Apple Silicon 搭載 Mac、Git、curl、shasum、install
- ローカルの Orca と Orca CLI、ログイン済みの Claude Code または Codex CLI、同じ製品の既存 Bot
- シェルと Orca の PATH に `$HOME/.local/bin` を含めます。

## インストール

公開版 **v0.7.1** は以下のバイナリと同じタグのプラグインで利用できます。**main 開発版**では Bot 作成機能を削除し、Home で直接依頼すると対象の照合と Item の開始まで行います。公開版にはこの新しい開始処理は含まれません。

main を試す場合は Go 1.22 以上を用意し、リポジトリ直下で `GOBIN="$HOME/.local/bin" go install ./cmd/pstack-orca` を実行します。バイナリ導入を省略し、プラグインの参照先も `#main` または `--ref main` に変更してください。CLI とプラグインは同じ版で使います。

### CLI（macOS arm64）

Orca と同じユーザーで [v0.7.1](https://github.com/ishii1648/pstack-orca/releases/tag/v0.7.1) をダウンロードし、SHA-256 を照合してから配置します。

```sh
(
  set -eu
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cd "$tmp"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.7.1
  bin=pstack-orca-darwin-arm64
  curl -fLsS -O "$url/$bin" -O "$url/$bin.sha256"
  shasum -a 256 -c "$bin.sha256"
  chmod +x "$bin"
  test "$("./$bin" version)" = 0.7.1
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$bin" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ版か確認します。

#### Claude Code

```sh
claude plugin marketplace add 'ishii1648/pstack-orca#v0.7.1'
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

#### Codex

```sh
codex plugin marketplace add ishii1648/pstack-orca --ref v0.7.1
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

## 使い方

Orca UI で用意した Bot の Home から、使っている製品の Skill を一度呼びます。

| 製品 | 依頼例 |
| --- | --- |
| Claude Code | `/pstack-orca:poteto-mode 注文数を集計して` |
| Codex | `$poteto-mode 注文数を集計して` |

対象が複数ある場合は、`$poteto-mode /src/shop で注文数を集計して` のように Git ルートの絶対パスを添えます。続報は同じ Home で伝えてください。専用の初期設定やモード指定は不要です。

開発版では Agent が仕様や手法を判断し、レビューが必要なときだけ成果物全体と検証結果を提示します。判断記録はローカルの `~/.pstack-orca-decisions` に対象別に保存します。依頼に秘密を含めないでください。
