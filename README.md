# Orca で Project Bot を使う

## インストール

ローカルの Orca と Orca CLI、Git、Go 1.22 以降、Codex CLI を用意します。Codex 版 pstack を同じユーザーの `~/.agents/skills` に配置してください。Worker は `poteto-mode/worker.md` を使います。

次の例は専用の checkout を保持します。同名の CLI がある場合は置き換える前に退避してください。

```sh
mkdir -p "$HOME/src" "$HOME/.local/bin" "$HOME/.agents/skills"
git clone https://github.com/ishii1648/pstack-orca.git "$HOME/src/pstack-orca"
cd "$HOME/src/pstack-orca"
GOBIN="$HOME/.local/bin" go install .
ln -s "$PWD/.agents/skills/setup-project-bot" "$HOME/.agents/skills/setup-project-bot"
```

## 使い方

既存の Orca Bot のホームチャットで依頼します。Skill が見つからない場合は「`~/src/pstack-orca/.agents/skills/setup-project-bot/SKILL.md` を読んで」と先頭に付けます。

**新規**　「~/src/shop 用に Shop という Project Bot を作って。作成後の初期設定もお願い」

カードを確認して **Create bot** を選びます。自動で続かない場合は元のチャットで「作成したので設定を続けて」と伝えます。新しい Bot は本人が許可するまで読み取りと報告だけを行います。

**既存**　「この Bot を ~/src/shop の Project Bot に設定して。SOUL.md の管理区間と専用の記録先を初期化して」

設定後は対象 Bot の新しいチャットで「テストの失敗原因を調べて」のように依頼します。Worker には poteto-mode を自動で指示します。Prototype Gate は既定で有効、PR Open Gate は無効です。依頼ごとに変更できます。push や PR 作成の許可は別に指定してください。
