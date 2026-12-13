# pstack-orca

## Codex

### 前提条件

Orca の Project Bot と Worker に Codex を選びます。両方の実行先で Git、Go 1.22 以上、Orca CLI、ログイン済みの Codex CLI を用意します。

### インストール

各ユーザー環境で実行します。

```sh
codex plugin marketplace add ishii1648/pstack-orca
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

`enabled` が `true` になったら、対象リポジトリを扱える Project Bot の新しいチャットを開きます。

### 使い方

> $poteto-mode で、このリポジトリの検索結果が重複する不具合を直して。試作 Gate あり、PR Open Gate なし。ローカルで修正とテストまで。PR は作らないで。

Item で対象版を試し、「試作を承認」または「差し戻す」を選びます。PR Open Gate を有効にした場合は、PR の差分と検証結果を確認し「本成果物を承認」または「差し戻す」を選びます。

## Claude Code

### 前提条件

Orca の Project Bot と Worker に Claude Code を選びます。両方の実行先で Git、Go 1.22 以上、Orca CLI、ログイン済みの Claude Code を用意します。

### インストール

各ユーザー環境で実行します。

```sh
claude plugin marketplace add ishii1648/pstack-orca
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

`pstack-orca@pstack-orca` の `enabled` が `false` なら `claude plugin enable pstack-orca@pstack-orca` を実行します。対象リポジトリを扱える Project Bot の新しいチャットを開きます。

### 使い方

> /pstack-orca:poteto-mode このリポジトリの検索結果が重複する不具合を直して。試作 Gate あり、PR Open Gate なし。ローカルで修正とテストまで。PR は作らないで。

Item で対象版を試し、「試作を承認」または「差し戻す」を選びます。PR Open Gate を有効にした場合は、PR の差分と検証結果を確認し「本成果物を承認」または「差し戻す」を選びます。
