# pstack-orca

## 前提条件

- ローカルの Orca に、使う製品の既存 Bot、Orca CLI、ログイン済みの Claude Code または Codex CLI を用意し、Orca の PATH に `$HOME/.local/bin` を含めます。
- main の開発版 0.4.0 は導入時に Git と Go 1.22 以上が必要です。[公開版 0.2.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.2.0) とは組み合わせないでください。

## インストール

### CLI

Orca と同じユーザーで実行します。

```sh
(
  set -eu
  src="$(mktemp -d)"
  git clone --depth 1 --branch main https://github.com/ishii1648/pstack-orca.git "$src"
  go -C "$src" build -o "$src/pstack-orca" ./cmd/pstack-orca
  test "$("$src/pstack-orca" version)" = 0.4.0
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$src/pstack-orca" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.4.0 か確認します。

#### Claude Code

```sh
claude plugin marketplace add ishii1648/pstack-orca
claude plugin install pstack-orca@pstack-orca
claude plugin list --json
```

#### Codex

```sh
codex plugin marketplace add ishii1648/pstack-orca --ref main
codex plugin add pstack-orca@pstack-orca
codex plugin list --marketplace pstack-orca --json
```

## 使い方

### タスクを依頼する

既存の Orca Bot の新しい Home で、Claude Code は `/pstack-orca:poteto-mode`、Codex は `$poteto-mode` に続けて依頼します。

> ~/src/shop の検索結果の重複を直して。ローカルでの修正とテストを許可します。PR は作らないで。

### Human Gate の既定値

試作完了時（proto）と PR 作成時（pr）にオーナーの判断を待つかを、各 Bot の `SOUL.md` に次の形式で指定できます。例は未指定時の既定値です。

```text
pstack-orca.proto=on
pstack-orca.pr=off
```

各項目は依頼での明示指定（`off` を含む）、`SOUL.md`、上記の既定値の順で決まります。開始後は同じ Item の選択を維持します。オーナーは **Human Review** で対象版を確認し、承認または差し戻しを選びます。

移行時は CLI とプラグインをそろえて更新してください。旧管理区間（`pstack-orca:begin` ～ `pstack-orca:end`）が残っている場合、既定値の読み込みは保留されます。権限や制約を維持し、必要な設定を上記の形式に移してください。プラグインは Bot を作成せず、SOUL.md や旧版の設定・作成記録も書き換えません。
