# pstack-orca

## 前提条件

- ローカルの Orca に、使う製品の既存 Bot、Orca CLI、ログイン済みの Claude Code または Codex CLI を用意し、Orca の PATH に `$HOME/.local/bin` を含めます。
- main の開発版 0.3.1 は導入時に Git と Go 1.22 以上が必要です。[公開版 0.2.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.2.0) の CLI は `create` に対応していません。

## インストール

### CLI

Orca と同じユーザーで実行します。

```sh
(
  set -eu
  src="$(mktemp -d)"
  git clone --depth 1 --branch main https://github.com/ishii1648/pstack-orca.git "$src"
  go -C "$src" build -o "$src/pstack-orca" ./cmd/pstack-orca
  test "$("$src/pstack-orca" version)" = 0.3.1
  mkdir -p "$HOME/.local/bin"
  install -m 755 "$src/pstack-orca" "$HOME/.local/bin/pstack-orca"
)
```

### プラグイン

使う製品の手順を実行し、一覧で `pstack-orca@pstack-orca` が有効で CLI と同じ 0.3.1 か確認します。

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

| 操作 | Claude Code | Codex |
| --- | --- | --- |
| Bot 作成 | `/pstack-orca:setup-task-bot` | `$setup-task-bot` |
| タスク依頼 | `/pstack-orca:poteto-mode` | `$poteto-mode` |

### Task Bot を作る

同じリポジトリの Task Bot があれば再利用します。新規の場合は既存 Bot の新しい Home で次のコマンドを実行します。Skill を使う場合は `pstack-orca create` を表の「Bot 作成」に置き換えます。通常のシェルからは作成できません。

```text
pstack-orca create --name Shop --repo ~/src/shop --agent claude
```

名前、Git ルートの絶対パス（`~/` も可）、Home と同じ製品（`claude` または `codex`）を空白なしで各1回指定します。

オーナーが作成カードで **Create bot** を選ぶと、自動で初期設定まで進みます。約1分の待機が終わった場合や中断時は、カード確定後に同じ Home で同じコマンドを再実行します。

### タスクを依頼する

`configured` が返ったら、Task Bot の新しい Home で表の「タスク依頼」に続けて依頼文を入力します。

> 検索結果の重複を直して。ローカルでの修正とテストを許可します。PR は作らないで。

既定では試作が完了すると、**Human Gate** でオーナーの判断を待ちます。オーナーは **Human Review** で提示された版の試作品を確認し、「試作を承認」または「差し戻す」を選びます。
