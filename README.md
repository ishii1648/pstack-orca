# pstack-orca

## 前提条件

- ローカルの Orca に、使う製品の既存 Bot、Orca CLI、ログイン済みの Claude Code または Codex CLI を用意し、Orca の PATH に `$HOME/.local/bin` を含めます。
- 対応環境は Apple Silicon 搭載 Mac です。対象リポジトリの確認には実行時にも Git が必要です。導入には curl、shasum、install を使います。

## インストール

[公開版 v0.6.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.6.0) に CLI とプラグインをそろえます。main 開発版とは互換性がありません。

### CLI

Orca と同じユーザーで実行します。

```sh
(
  set -eu
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cd "$tmp"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.6.0
  bin=pstack-orca-darwin-arm64
  curl -fLsS -O "$url/$bin" -O "$url/$bin.sha256"
  shasum -a 256 -c "$bin.sha256"
  chmod +x "$bin"
  test "$("./$bin" version)" = 0.6.0
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$bin" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.6.0 か確認します。

#### Claude Code

```sh
claude plugin marketplace add 'ishii1648/pstack-orca#v0.6.0'
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

#### Codex

```sh
codex plugin marketplace add ishii1648/pstack-orca --ref v0.6.0
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

## 公開版 v0.6.0 の使い方

新規作成はローカルの既存 Bot の Home で実行します。カードの内容を確認して **Create bot** を選び、以後は作成先の Home でやり取りします。

| 操作 | Claude Code | Codex |
| --- | --- | --- |
| 作成（`pstack-orca create` と同じ引数） | `/pstack-orca:create-bot` | `$create-bot` |
| 直接依頼 | `/pstack-orca:poteto-mode` | `$poteto-mode` |

`--repo` は Git ルート、`--task-file` は依頼本文の UTF-8 ファイルです。どちらも絶対パスで指定します。新規作成ごとに別の ID と名前を使います。再送時は ID・引数・本文を変えず、結果不明時は元のカードと作成先を確認します。

### Project

同じリポジトリで文脈を引き継ぐ場合に使います。初回依頼は任意です。

```text
pstack-orca create --request shop-01 --mode project --name Shop --repo /src/shop
```

この例では確定後に依頼を待ちます。`--task-file` を付けると初回依頼が自動で始まります。次の依頼や既存 Bot への依頼は、その Home で表の「直接依頼」に続けて入力します。

> 検索結果の重複を直して。ローカルでの修正とテストを許可します。PR は作らないで。

### Standalone

1依頼専用の Bot を作ります。初回依頼は必須です。

```text
pstack-orca create --request search-01 --mode standalone --name Search01 --repo /src/shop --task-file /src/task.txt
```

確定後、作成先で再入力や続行指示なしに最初の Human Gate または完了まで進みます。完了後は履歴を残してアーカイブ候補とします。

## main 開発版限定の短縮コマンド

以下の操作には main の CLI とプラグインが必要です。公開版 v0.6.0 では使えません。

対象リポジトリ内のシェルで実行します。ローカルで利用できる作成元 Bot が複数ある場合は、`orca bot list --json` で ID を確認し、先に `export PSTACK_ORCA_BOT=作成元のID` を設定します。作成元の Home でカードを確認し、**Create bot** を選びます。以後のやり取りは作成先の Home で行います。

既存 Bot の Home では、上の表の「作成」Skill にも短縮引数を渡せます。対象を特定できない場合は `--repo /src/shop` のように Git ルートの絶対パスを指定します。

| 用途 | コマンド |
| --- | --- |
| 継続利用する Project を作成 | `pstack-orca create --project` |
| Project を作成して初回依頼を開始 | `pstack-orca create --project "注文数を集計して"` |
| 1依頼専用の Standalone を作成 | `pstack-orca create "検索結果が重複する原因を調べて"` |

同じリポジトリ・本文は再送扱いです。同文を別件として依頼するときだけ新しい `--request search-02` を付けます。結果が不明な間は ID を変えず、元のカードと作成先を確認してください。
