# pstack-orca

## Codex

### 前提条件

Apple シリコン搭載の Mac に、Codex で動く既存の Orca Bot、Orca CLI、ログイン済みの Codex CLI、Git を用意します。対象はローカルの Git リポジトリです。

### インストール

Orca と同じユーザーで実行します。

```sh
codex plugin marketplace add ishii1648/pstack-orca
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
(
  set -eu
  cd "$(mktemp -d)"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.2.0
  file=pstack-orca-darwin-arm64
  curl -fsSLO "$url/$file"
  curl -fsSLO "$url/$file.sha256"
  shasum -a 256 -c "$file.sha256"
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$file" "$HOME/.local/bin/pstack-orca"
  "$HOME/.local/bin/pstack-orca" version
)
```

`pstack-orca@pstack-orca` が `enabled: true` で、バイナリと同じ版か確認します。

### 使い方

1. 既存 Bot の新しい Home チャットで依頼します。

   > $setup-project-bot ~/src/shop 用に Shop という Codex の Project Bot を作成し、初期設定まで行って。

2. 作成カードの名前と実行環境を確認し、本人が **Create bot** を選びます。作成後に設定が続かない場合は、元の Home で「作成したので初期設定を続けて」と伝えます。
3. 設定完了後、Shop の新しい Home チャットで依頼します。

   > $poteto-mode 検索結果の重複を直して。ローカルでの修正とテストを許可します。試作 Gate あり、PR Open Gate なし。PR は作らないで。

Gate では対象版を確認し、「試作を承認」「本成果物を承認」の該当する方か「差し戻す」を選びます。

## Claude Code

### 前提条件

Apple シリコン搭載の Mac に、Claude Code で動く既存の Orca Bot、Orca CLI、ログイン済みの Claude Code CLI、Git を用意します。対象はローカルの Git リポジトリです。

### インストール

Orca と同じユーザーで実行します。

```sh
claude plugin marketplace add ishii1648/pstack-orca
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
(
  set -eu
  cd "$(mktemp -d)"
  url=https://github.com/ishii1648/pstack-orca/releases/download/v0.2.0
  file=pstack-orca-darwin-arm64
  curl -fsSLO "$url/$file"
  curl -fsSLO "$url/$file.sha256"
  shasum -a 256 -c "$file.sha256"
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$file" "$HOME/.local/bin/pstack-orca"
  "$HOME/.local/bin/pstack-orca" version
)
```

`pstack-orca@pstack-orca` が `enabled: true` で、バイナリと同じ版か確認します。

### 使い方

1. 既存 Bot の新しい Home チャットで依頼します。

   > /pstack-orca:setup-project-bot ~/src/shop 用に Shop という Claude Code の Project Bot を作成し、初期設定まで行って。

2. 作成カードの名前と実行環境を確認し、本人が **Create bot** を選びます。作成後に設定が続かない場合は、元の Home で「作成したので初期設定を続けて」と伝えます。
3. 設定完了後、Shop の新しい Home チャットで依頼します。

   > /pstack-orca:poteto-mode 検索結果の重複を直して。ローカルでの修正とテストを許可します。試作 Gate あり、PR Open Gate なし。PR は作らないで。

Gate では対象版を確認し、「試作を承認」「本成果物を承認」の該当する方か「差し戻す」を選びます。
