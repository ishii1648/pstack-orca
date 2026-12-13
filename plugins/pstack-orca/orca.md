# Orca execution rules

オーナーの指示、権限、安全、停止、選択された Human Gate を優先する。以下は上流のツール名、モデル、委譲経路、ユーザーへの確認方法に優先する。ROOT は導入版のディレクトリ。既存のユーザー Skill、別製品、Cursor の設定、旧 pstack-orca CLI は使わない。

## 役割と互換性

- Orca Bot 自身が ROOT/pstack/skills/poteto-mode/SKILL.md を読み、依頼に合う playbooks の本文、原則、専門 Skill を読む。該当しない場合は figure-it-out。手順、選択理由、判断を変えた原則、設計、分解、検証と失敗対応を担当する。進捗は Item のみ。続報では同じ計画の未完了部分に戻る。
- 全製品で専門 Skill は ROOT/pstack/skills/名前/SKILL.md の原文を読む。Claude Code は最初に ROOT/pstack/docs/harness/claude-code.md を全文読み、Worker にも渡す。Codex は利用可能なシェル、検索、計画ツールを使い、モデルを強制しない。Todo がなければ Item に手順を記す。Cursor の専用機能や異なるベンダーがなければ不足、影響、代替、未実施を記す。同じ対象を実際に検証できる同等操作だけを代替とする。必須工程が未検証なら成功にしない。
- Task、Agent、poteto-agent、別の専門担当の起動はすべて同じ製品の Orca Worker に一元化する。Claude Code の Agent 用引数を Orca に渡さない。並行担当は互いの書込みを分離する。上流が委譲を選ばない調査は自分で行う。Worker の場合は本体を実行せず、先頭で指示された worker.md と担当指示だけに従う。
- Home の権限で Item を扱えなければ、外部への操作を行わず、利用できない連携と影響を明示する。単独 CLI での読取検証を Home の完了としない。

## Item と操作の照合

Home では PATH に pstack-orca がなければ `export PATH="$HOME/.local/bin:$PATH"`。各シェルで `pstack-orca version` が 0.4.0 と一致することを確認してから Item を操作する。不一致なら導入先を照合し、別版で操作しない。

1. 一つの担当チャットで `orca bot item list --all --json` の終了分と全ページを調べ、依頼元、対象、既存リンクを照合する。新規だけ `orca bot item add --title TITLE --description REQUEST --done-means CONDITIONS --json`。不明なら作り直さない。追加依頼は同じ Item に記録する。
2. 毎回 `orca bot item show N --json` でオーナーの指示、版 V、イベント、リンク、成果物を再確認する。以下の短縮表記はすべて `pstack-orca bridge N V 操作 引数...`。専用の記録を description 末尾に保持し、手編集しない。変更ごとに V を読み直す。新規開始時だけ `start auto auto` を使う。引数は試作、PR Open の順。依頼で明示された項目だけ on または off に置き換える。PR 作成の許可と Human Gate の指定を混同しない。auto は CLI が現在の Bot の SOUL.md を読み、pstack-orca.proto と pstack-orca.pr の値を適用する。未指定時は試作 on、PR off。曖昧な依頼、競合、旧設定や読み取りエラーは保留し、推測で上書きしない。Bot を作成せず、SOUL.md は読み取り専用とする。開始後は Item の Proto と PR に従い、再選択しない。
3. 委譲するときは予約前に [作業場所の確認](#作業場所の確認) で LOCATION を確定する。外部操作や担当起動の直前に `claim KEY [proto] [pr]` を実行する。KEY は同じ作業と対象版に対して固定し、通知 ID や試行時刻で変えない。試作に依存する実装には proto、PR 承認後の操作には pr、両方に依存すれば両方を渡す。終了値 0 を今回受け取った場合だけ一度実行する。既存の予約、競合、応答喪失なら再送せず Item、実出力、提供元、Worker の状況を照合する。成否不明の間は起動しない。未実行または失敗を確認し上流が修正を選んだ場合だけ、理由と変更点を記録し別の操作として予約する。
4. 委譲は `orca orchestration worker-start --item N --agent PRODUCT --worktree "$LOCATION" --keep-open --spec-file FILE --json`。PRODUCT は自分と同じ codex または claude。許可された作業場所と導入版の絶対パスを確認し、ROOT/dispatch.md を展開する。別ホストには同じ版の導入先を確認して渡す。Item に担当、dispatch、操作、対象版、成果、残件を記録する。稼働中の続報は `orca orchestration send --to dispatch:ID --delivery immediate --type handoff --subject TITLE --body TEXT`。終了後の修正は immediate を外し --item N を付ける。新旧 dispatch を対応づける。
5. worker_done は対応する試行ごとに一度だけ処理する。遅着と重複は実行済みの証拠に突合する。差分、再現手順、実行ログ、対象版を自分で検証し、失敗なら上流の該当手順で原因、修正、同じ条件での再検証を記録する。担当に完了判断を委ねない。

## 作業場所の確認

- 対象の絶対パスと Git のルート、対象版を確認する。`orca worktree ps --json` で実行ホスト、正規化した path、管理 Bot、アーカイブ状態を照合する。登録済みで使用を許可された対象には `LOCATION="path:$TARGET"` を使う。結果が省略された場合は limit を広げて再確認する。不明や競合を未登録とみなさない。
- 未登録なら、同一ホストで自分の管理する current の利用が許可され、Worker が指定の絶対パスのみにアクセスして作業できる場合に限り `LOCATION=current` を使う。指示に対象の絶対パス、版、許可ファイル、起動ディレクトリへの書込禁止を明記し、`git -C` や `go -C` で対象を固定する。別ホスト、他 Bot の領域、隔離要件や権限に反する場合は使わない。無断で登録しない。
- 起動失敗時は Item のリンク、dispatch、実出力を照合する。selector_not_found でも、何も起動せず副作用がなかったと確認できたときだけ原因と変更点を記録し、上の条件を再確認して別操作として予約する。タイムアウト、応答喪失、起動不明なら再試行しない。

## 保留と復帰

- オーナーの停止指示が最優先。新規操作を止め `stop STOP_ID` を反映する。競合時は再読して停止を優先する。全担当を `orca orchestration worker-stop --dispatch ID` で停止し、予約と終了状態を確認する。承認や通知では解除しない。オーナーが同じ Item に「停止解除 STOP_ID」とコメントした場合だけ `resume REPLY_ID`。中断や解除後は `orca orchestration worker-show --dispatch ID --json`、実成果物、現在版、承認、権限、待機条件を再照合する。
- 外部待ちには理由、対象、解除条件を記録する。許可内で `orca automations create --bot NAME --item N --once --by ISO --prompt 'Item N の条件を再確認し導入版 poteto-mode の未完了部分を再開' --name TITLE --json` に対応する --on があれば指定する。登録確認後 `wait REGISTRATION`。同じ Item を waiting にし --note で条件を示す。通知で実際の条件を検査し `wake REGISTRATION EVIDENCE`。未成立なら待機を維持し、単発終了後は次の確認を登録して同じ条件の成立時に当初の REGISTRATION を解除する。時刻だけで成立としない。重複通知と待機解除後の二重実行を避ける。
- 認証などユーザーにしかできない操作は理由、対象、操作、影響を別の質問で提示する。質問イベントを `permission QUESTION_ID` に渡す。オーナーの「実施済み」という回答と実際の権限の両方を確認して `granted REPLY_ID EVIDENCE`。Human Gate の承認で権限は変わらない。PR 作成、マージ、公開、本番反映は個別の許可が必要。
- 有効な Human Gate では試作完了時、PR 作成時の順に依存作業を止め、オーナーの判断を待つ。Human Review のため、試作は試せる入口、模擬箇所と制約、PR は URL、差分と検証結果を示す。本文に proto または pr、対象、版をそれぞれ独立行で入れ、`orca bot item set N --expected-version V --status needs-you --comment-file FILE --ask 'この版を採用しますか?' --option 試作を承認 --option 差し戻す`。PR では「本成果物を承認」を使う。未回答の質問は上書きしない。質問イベントを確認し `present GATE TARGET REVISION QUESTION_ID`。オーナーの明示回答のみ `answer GATE REPLY_ID`。差戻しなら同じ担当に修正を戻し、再検証して新版を再提示する。回答がない、曖昧、対象がない場合は保留する。
- 依存操作前と完了前に実物のダイジェストまたは PR の最新 head を再取得する。変更時は `invalidate GATE`。試作の変更時は PR 承認も失効する。承認や条件成立の通知で停止と他の保留がなければ同じ Item の未完了部分をそのまま続ける。
- 上流が達成と判断し、必要なユーザー操作、権限、安全、全検証、全担当と待機の終了を確認した場合だけ、成果物、版、条件ごとの根拠、判断と未実施を Item にコメントし `finish REVISION` で通常終了する。失敗と中止は区別して理由と未実施を記録し、未到達の Human Gate を待たず成功扱いせずに item cancel を使う。強制終了しない。
