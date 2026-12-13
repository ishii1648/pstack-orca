# pstack-orca

## 前提条件

- Apple Silicon 搭載 Mac、Git、curl、shasum、install
- ローカルの Orca と Orca CLI、ログイン済みの Claude Code または Codex CLI、同じ製品の既存 Bot
- シェルと Orca の PATH に `$HOME/.local/bin` を含めます。

## インストール

**main の Bot 内限定版は未リリースです。** 公開済みの [v0.7.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.7.0) は、通常シェルから既存 Bot を自動選択または `PSTACK_ORCA_BOT` で指定し、カード提示を中継できます。main ではこの中継を廃止しました。どちらも版表示は `0.7.0` なので、導入元も確認してください。

### main を使う場合

Go 1.22 以上で main のリポジトリ直下から `GOBIN="$HOME/.local/bin" go install ./cmd/pstack-orca` を実行します。プラグインは下の手順の `#v0.7.0` または `--ref v0.7.0` をそれぞれ `#main` または `--ref main` に変更します。公開版の CLI のダウンロードは省略します。

### 公開版 v0.7.0 の CLI

Orca と同じユーザーで [v0.7.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.7.0) をダウンロードし、SHA-256 を照合してから配置します。

```sh
(
  set -eu
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cd "$tmp"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.7.0
  bin=pstack-orca-darwin-arm64
  curl -fLsS -O "$url/$bin" -O "$url/$bin.sha256"
  shasum -a 256 -c "$bin.sha256"
  chmod +x "$bin"
  test "$("./$bin" version)" = 0.7.0
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$bin" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.7.0 か確認します。

#### Claude Code

```sh
claude plugin marketplace add 'ishii1648/pstack-orca#v0.7.0'
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

#### Codex

```sh
codex plugin marketplace add ishii1648/pstack-orca --ref v0.7.0
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

## 使い方

**既存のローカル Orca Bot の Home チャット**を開きます。Claude Code では `/pstack-orca:create-bot`、Codex では `$create-bot` の後ろに以下の引数を付けてください。Home で Agent が実行する CLI は `pstack-orca create` に同じ引数を付けたものです。

| 用途 | 引数の例 |
| --- | --- |
| 継続利用する Project を作成 | `--project --repo /src/shop` |
| Project を作成して初回依頼を開始 | `--project --repo /src/shop "注文数を集計して"` |
| 1依頼専用の Standalone を作成 | `--repo /src/shop "検索結果が重複する原因を調べて"` |

`/src/shop` は対象の Git ルートの絶対パスに置き換えます。Home 自体は対象にできません。短縮形式で作業ディレクトリが対象リポジトリ内にある場合だけ `--repo` を省略できます。明示形式では `--request search-02 --mode standalone --name Search02 --repo /src/shop --task-file /tmp/task.txt` のように指定します。

main では通常シェルや Bot 外の Orca Project からの作成はエラーになります。既存 Bot の件数や `PSTACK_ORCA_BOT` の値に関係なく、送信、カード提示、要求の保存は行いません。既存 Bot がなければ、先に Orca の **Bots → ＋ → New bot** から作成してください。

作成元の Home でカードを確認して **Create bot** を選びます。初回依頼があれば作成先で自動的に始まります。既存 Bot に直接依頼する場合はその Home で Claude Code の `/pstack-orca:poteto-mode` または Codex の `$poteto-mode` を使います。

Standalone で同じ依頼を別件として作るときだけ、新しい `--request search-02` を付けます。結果が不明な場合や旧版で中継待ちの要求は、再発行せず元の Home と作成先を確認してください。
