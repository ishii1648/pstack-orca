# Orca Bot で一件の依頼を進める

親 Bot は [project-bot](.agents/skills/project-bot/SKILL.md) を読み、Orca の Item、Worker、本人への質問、単発通知を使って依頼を管理します。`pstack-orca` は親が呼び出す Go コマンドです。Item ごとの JSON に依頼、試行、承認、検証結果を記録し、次に進める仕事を返します。常駐プロセスはありません。

## 1. 安定した場所に導入する

Bot が動くマシンで作業します。macOS または Linux、Git、Go 1.22 以降を使います。Go はビルドと検証用です。配布したバイナリの実行には Python、jq、Go は不要です。運用には Orca CLI と接続済みの Orca、対象リポジトリで動く Codex Worker、Codex 版 pstack が必要です。

一時的な Worker の worktree は終了時に消える場合があります。次の例では専用 checkout を保持します。既にある場合は clone を省き、リモートと変更の有無を確認してください。

```sh
mkdir -p "$HOME/src" "$HOME/.local/bin"
git clone https://github.com/ishii1648/pstack-orca.git "$HOME/src/pstack-orca"
cd "$HOME/src/pstack-orca"
git remote get-url origin
git status --short --branch
go version
go test -count=1 ./...
GOBIN="$HOME/.local/bin" go install .
export PATH="$HOME/.local/bin:$PATH"
command -v pstack-orca
go version -m "$(command -v pstack-orca)"
PSTACK_ORCA_TEST_BIN="$(command -v pstack-orca)" go test -count=1 ./verification
```

`go install .` はビルドして同名の実行ファイルを置き換えます。既存版を残す場合は別の GOBIN で検証してください。最後の試験は指定した実行ファイルを別プロセスで起動します。Orca は試験用の代役で、本人への質問や外部 PR の作成は行いません。

## 2. 親 Bot と作業場所を選ぶ

既存 Bot を使う場合は、そのホームチャットで `orca bot list --json` と `orca worktree ps --json` を実行させます。対象リポジトリの作業場所と権限を確認します。別の Bot が管理する作業場所を引き継がないでください。

新規の場合は、既存 Bot のチャットから次の作成提案を依頼できます。Orca 1.4.309 の `orca bot create --help` に沿った例です。

```sh
orca bot create --offer --name project-bot --agent codex --purpose '指定されたリポジトリの依頼を一件ずつ管理する'
```

カードの名前と実行環境を確認して **Create bot** を選びます。提案だけでは作成されません。新規 Bot は最初は読取りと報告だけを行います。作成後は新しい Bot のホームチャットで次に進みます。

対象リポジトリを Orca で開きます。親が `orca worktree ps --json` で作業場所を識別できることを確認します。Worker の依頼には対象の絶対パスと許可範囲を明記します。スキルの checkout と作業対象は別にできます。

## 3. 親と Worker の環境を確認する

親 Bot のホームチャットから次を実行させます。手元のターミナルの PATH は既に起動中の Bot に引き継がれない場合があります。

```sh
command -v orca
command -v pstack-orca
orca bot item list --all --json
cd "$HOME/src/pstack-orca"
pwd -P
test -r .agents/skills/project-bot/SKILL.md
umask 077
mkdir -p "$HOME/.local/state/pstack-orca/project-bot"
```

`command -v` が導入先を指さない場合は、親が CLI を呼ぶシェルで毎回 `export PATH="$HOME/.local/bin:$PATH"` を先に実行します。Bot ごとに記録先を分けます。親だけが読み書きできる場所を選び、既存ディレクトリの権限も確認してください。

Codex Worker が実行される側には Codex 版 pstack を `~/.agents/skills` に配置します。このリポジトリには同梱していません。Worker と同じユーザー、同じマシンで次を確認します。

```sh
command -v codex
test -r "$HOME/.agents/skills/poteto-mode/worker.md"
test -r "$HOME/.agents/skills/poteto-mode/SKILL.md"
test -r "$HOME/.agents/skills/poteto-mode/agents/poteto-agent.md"
test -r "$HOME/.agents/skills/poteto-mode/playbooks/investigation.md"
test -r "$HOME/.agents/skills/poteto-mode/playbooks/bug-fix.md"
```

必要な手順が欠けていれば、その工程を未実施として記録します。親は [Worker 依頼文](.agents/skills/project-bot/worker.md) の先頭のホームを Worker 側の実体パスに展開します。

## 4. SOUL.md に運用方針を追記する

対象 Bot のホームで `pwd -P` と `test -f SOUL.md` を確認します。既存の本文と権限を確認し、以下をその Bot の SOUL.md に追記します。山括弧の箇所は実際の絶対パスに置き換えます。読み取り専用の Bot には、必要な操作を本人が許可した範囲で追加してください。

```text
対象は <作業リポジトリの絶対パス>。この Bot が依頼の親を務める。
依頼、続報、worker_done、本人回答、停止解除、待機解除のたびに
<専用checkoutの絶対パス>/.agents/skills/project-bot/SKILL.md を読み直して適用する。
親は Item の作成・更新と、その依頼に紐づく Codex Worker の起動・継続を担当する。
記録は <非公開記録先の絶対パス>/item-番号.json に一本化する。
許可は依頼に明記された範囲に限定する。変更から push、PR、マージ、公開を推定しない。
このプロジェクトの Gate 既定例は project={"proto":true,"pr":false}。
依頼ごとの明示指定を優先し、開始時に固定する。未設定の Gate は保留する。
本人操作は Gate と別に照合する。検証目的で本人への質問を作らない。
```

Gate の例は運用方針に合わせて変更します。親が [start イベント](.agents/skills/project-bot/events.md) に値を転記します。CLI は SOUL.md を直接読みません。新しいチャットでスキルの場所、記録先、許可範囲、両 Gate の既定値を親に読み返させます。

## 5. 隔離した初回タスクを試す

専用 checkout で `go run ./verification fixture` を実行します。加算に誤りのある新規 Git リポジトリの絶対パスが出ます。これを Orca の試験用作業場所として開き、今回だけの対象として明示します。親に次を依頼します。

> 今回の対象は <fixture の絶対パス> のみ。加算の不具合を調査し、calc.go の a - b を a + b に修正する。go test calc.go calc_test.go の成功と calc.go だけの変更を親が独立に確認し、差分と対象版を報告する。コミット、外部操作、本人への質問は禁止。Prototype Gate と PR Open Gate は今回どちらも無効。

親が Item を一件だけ作り、調査だけの報告で終了せず、検証後に納品することを確認します。親が `orca bot item show 番号 --json` で担当の終了と Item の完了を確認します。記録の読取りには次を使います。STATE は今回の JSON の絶対パスです。

```sh
printf '%s\n' '{"op":"show"}' | pstack-orca event "$STATE"
```

成功時は `status` が `success`、`dispatch` が null です。各条件の `checks` と `result` の版が一致することを確認します。調査と修正を分けて再送や担当交代まで試す場合は [実機手順](verification/live.md) を使います。

## 更新と切り分け

- 実行中の依頼の版を記録し、更新中は新しい操作を開始しません。専用 checkout で変更がないことを確認し、`git pull --ff-only` の後に手順 1 の試験、導入、手順 3 の確認を繰り返します。既存記録は保持します。
- `event` の終了値 2 は入力や状態の拒否です。最新の `seq` と Item を再読します。応答喪失時は同じ id を使い、`dispatch` が null なら再起動しません。
- `held` は `needs`、`blocked`、`remaining` を確認します。`unknown` は担当の実行履歴と成果物を照合します。`wait-status` の `unknown` は待機終了の証明がない状態です。
- [ローカル納品の復旧](.agents/skills/project-bot/local.md)、[要件](docs/requirements.md)、[検証結果と未確認事項](verification/results.md) を参照してください。
