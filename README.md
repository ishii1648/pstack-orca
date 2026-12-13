# pstack-orca

## 前提条件

- ローカルの Orca に、使う製品の既存 Bot、Orca CLI、ログイン済みの Claude Code または Codex CLI を用意し、Orca の PATH に `$HOME/.local/bin` を含めます。
- main の開発版 0.6.0 は導入時に Git と Go 1.22 以上が必要です。[公開版 0.2.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.2.0) とは組み合わせないでください。

## インストール

### CLI

Orca と同じユーザーで実行します。

```sh
(
  set -eu
  src="$(mktemp -d)"
  git clone --depth 1 --branch main https://github.com/ishii1648/pstack-orca.git "$src"
  go -C "$src" build -o "$src/pstack-orca" ./cmd/pstack-orca
  test "$("$src/pstack-orca" version)" = 0.6.0
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$src/pstack-orca" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.6.0 か確認します。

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

### Bot を作る

ローカルの既存 Bot の Home で次のコマンドを実行します。Claude Code は `/pstack-orca:create-bot`、Codex は `$create-bot` に同じ引数を渡しても作成できます。

```text
pstack-orca create --request shop-01 --mode standalone --name Shop01 --repo /src/shop --task-file /src/task.txt
```

対象の Git ルートと初回依頼を書いた UTF-8 ファイルを絶対パスで指定します。新しい依頼には新しい ID と Bot 名を使い、再送時は引数と本文を変えません。

- `project` は継続利用し、初回依頼がなければ `--task-file` を省略できます。
- `standalone` は1依頼専用で初回依頼が必須です。完了後は履歴を残してアーカイブ候補とします。

カードを確認して **Create bot** を選びます。初回依頼があれば作成先の Home で自動的に開始し、以後の確認と続報もそこで扱います。中断時は同じコマンドで状態を確認してください。結果不明のときは新しい ID で再送しないでください。

### タスクを依頼する

既存の Orca Bot の新しい Home で、Claude Code は `/pstack-orca:poteto-mode`、Codex は `$poteto-mode` に続けて依頼します。

> ~/src/shop の検索結果の重複を直して。ローカルでの修正とテストを許可します。PR は作らないで。

### Human Gate の選び方

試作完了時（prototype）と PR 作成時（pr-open）の既定値はどちらも `on` です。Bot ごとに変える場合は `SOUL.md` で指定します。

```text
pstack-orca.proto=on
pstack-orca.pr=on
```

依頼に設定を書く必要はありません。開始時に Agent が試作と PR の必要性を個別に判断します。例えば、調査だけなら両方を無効にし、PR を作らない試作なら試作だけを有効にします。判断材料がなければ Bot の既定値を使います。

依頼での明示指定（`off` を含む）が最優先です。選択と理由は Item に保存し、再開時も維持します。オーナーは **Human Review** で対象版を確認し、承認または差し戻しを選びます。設定で権限や禁止事項は変わらず、必須の承認も省略できません。

移行時は CLI とプラグインをそろえて更新してください。旧管理区間（`pstack-orca:begin` ～ `pstack-orca:end`）が残っている場合、既定値の読み込みは保留されます。権限や制約を維持し、必要な設定を上記の形式に移してください。既存 Bot の SOUL.md や旧版の記録は変更しません。
