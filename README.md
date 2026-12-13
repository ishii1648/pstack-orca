# pstack-orca

## 前提条件

- ローカルの Orca に、使う製品の既存 Bot、Orca CLI、ログイン済みの Claude Code または Codex CLI を用意し、Orca の PATH に `$HOME/.local/bin` を含めます。
- main の開発版 0.7.0 は導入時に Git と Go 1.22 以上が必要です。[公開版 0.6.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.6.0) とは組み合わせないでください。

## インストール

### CLI

Orca と同じユーザーで実行します。

```sh
(
  set -eu
  src="$(mktemp -d)"
  git clone --depth 1 --branch main https://github.com/ishii1648/pstack-orca.git "$src"
  go -C "$src" build -o "$src/pstack-orca" ./cmd/pstack-orca
  test "$("$src/pstack-orca" version)" = 0.7.0
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$src/pstack-orca" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.7.0 か確認します。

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

対象リポジトリ内のシェルで実行します。ローカルで利用できる作成元 Bot が複数ある場合は、`orca bot list --json` で ID を確認し、先に `export PSTACK_ORCA_BOT=作成元のID` を設定します。作成元の Home でカードを確認し、**Create bot** を選びます。以後のやり取りは作成先の Home で行います。

既存 Bot の Home からは次の Skill を使えます。作成時は `pstack-orca create` を表の呼び出しに置き換えます。作業場所から対象を特定できない場合は `--repo /src/shop` のように Git ルートの絶対パスを指定します。

| 操作 | Claude Code | Codex |
| --- | --- | --- |
| 作成 | `/pstack-orca:create-bot` | `$create-bot` |
| 直接依頼 | `/pstack-orca:poteto-mode` | `$poteto-mode` |

### Project

リポジトリ名の Bot を作り、継続利用します。初回依頼を省くと確定後は待機します。

```sh
pstack-orca create --project
```

作成時に `--project "注文数を集計して"` とすると確定後に初回依頼が始まります。後続の依頼は同じ Home で「直接依頼」に続けて入力します。

### Standalone

依頼ごとに専用 Bot を作ります。本文は必須です。

```sh
pstack-orca create "検索結果が重複する原因を調べて"
```

確定後、再入力なしで最初の Human Gate または完了まで進みます。完了後は履歴を残してアーカイブ候補とします。

同じリポジトリ・本文は再送扱いです。同文を別件として依頼するときだけ新しい `--request search-02` を付けます。結果が不明な間は ID を変えず、元のカードと作成先を確認してください。

名前や本文ファイルを指定する場合は `pstack-orca create --request search-01 --mode standalone --name Search01 --repo /src/shop --task-file /src/task.txt` を使えます。`--mode project` では本文ファイルを省略できます。

### Human Gate の選び方

試作完了時（prototype）と PR 作成時（pr-open）の既定値はどちらも `on` です。Bot ごとに変える場合は `SOUL.md` で指定します。

```text
pstack-orca.proto=on
pstack-orca.pr=on
```

依頼に設定を書く必要はありません。開始時に Agent が試作と PR の必要性を個別に判断します。例えば、調査だけなら両方を無効にし、PR を作らない試作なら試作だけを有効にします。判断材料がなければ Bot の既定値を使います。

依頼での明示指定（`off` を含む）が最優先です。選択と理由は Item に保存し、再開時も維持します。オーナーは **Human Review** で対象版を確認し、承認または差し戻しを選びます。設定で権限や禁止事項は変わらず、必須の承認も省略できません。

移行時は CLI とプラグインをそろえて更新してください。旧管理区間（`pstack-orca:begin` ～ `pstack-orca:end`）が残っている場合、既定値の読み込みは保留されます。権限や制約を維持し、必要な設定を上記の形式に移してください。既存 Bot の SOUL.md や旧版の記録は変更しません。
