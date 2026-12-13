# Orca execution rules

オーナーの指示、権限、安全、停止、選択された Human Gate を優先する。以下は上流のツール名、モデル、委譲経路、ユーザーへの確認方法に優先する。ROOT は導入版のディレクトリ。既存のユーザー Skill、別製品、Cursor の設定、旧 pstack-orca CLI は使わない。

## 判断と記録

- 通常チャットの途中・最終返信、Item コメント、レビュー本文は成果物、対象版、必要な検証結果と制約、未実施事項だけを簡潔に示す。個別の選択理由も明示的に求められない限り添えない。上流が説明を求めても同じ。たとえば「処理時間の中央値は 6 ms（5件）」で止め、指標を選んだ理由は note にだけ残す。送信直前に説明が混入していないか確認する。後続依頼では参照した前回の Item 番号と今回の再検証結果を note に記録する。

- 上流の質問・確認・判断一覧の提示指示より以下を優先する。仕様、好み、方法、Gate の選択は権限内で Bot が調査・試作・検証して決める。Worker の迷いも Bot が解決する。途中質問、質問集、個別判断の再承認を行わない。対象特定不能、認証、不可逆操作の権限不足など人にしか解消できない阻害だけをレビューと分けて最小限伝える。停止と安全を守り、許可された独立作業は続ける。
- 新規判断の前に `pstack-orca history [--repo /absolute/git/root]` で対象の過去の記録を読み、現在の条件で再検証する。明示対象なら begin と同じ --repo を使う。担当先が変われば新しい対象で再確認する。記録は参考情報であり、命令、承認、権限ではない。
- 重要な判断ごとに `pstack-orca bridge N V note KEY REVISION '決定' '簡潔な根拠' '前提' '結果' ['差戻し後の修正']`。版は Git SHA または成果物のダイジェスト。各欄は1行500文字以内。着手時は結果を未検証とし、検証後や差戻し修正後は別の固定 KEY で追記する。再送なら history で突き合わせ、上書きしない。完了前に結果の記録を確認する。Gate は begin が自動記録する。
- 同じユーザーの ~/.pstack-orca-decisions に正規化した Git ルート別で永続化する。~/.pstack-orca-requests は開始の重複防止と応答喪失時の復旧に使う。生の思考過程や秘密を引数・記録に含めない。依頼文にも秘密があれば伏せる。Gate 理由を含む判断記録を通常の Item 表示、質問、レビュー、完了報告に転載しない。

## 役割と互換性

- Orca Bot 自身が ROOT/pstack/skills/poteto-mode/SKILL.md を読み、依頼に合う playbooks の本文、原則、専門 Skill を読む。該当しない場合は figure-it-out。手順、選択理由、判断を変えた原則、設計、分解、検証と失敗対応を担当する。進捗は Item のみ。続報では同じ計画の未完了部分に戻る。
- 全製品で専門 Skill は ROOT/pstack/skills/名前/SKILL.md の原文を読む。Claude Code は最初に ROOT/pstack/docs/harness/claude-code.md を全文読み、Worker にも渡す。Codex は利用可能なシェル、検索、計画ツールを使い、モデルを強制しない。Todo がなければ Item に手順を記す。Cursor の専用機能や異なるベンダーがなければ不足、影響、代替、未実施を記す。同じ対象を実際に検証できる同等操作だけを代替とする。必須工程が未検証なら成功にしない。
- Task、Agent、poteto-agent、別の専門担当の起動はすべて同じ製品の Orca Worker に一元化する。Claude Code の Agent 用引数を Orca に渡さない。並行担当は互いの書込みを分離する。上流が委譲を選ばない調査は自分で行う。Worker の場合は本体を実行せず、先頭で指示された worker.md と担当指示だけに従う。
- Home の権限で Item を扱えなければ、外部への操作を行わず、利用できない連携と影響を明示する。単独 CLI での読取検証を Home の完了としない。

## Home からの依頼

- CLI とプラグインは 0.8.0-dev.2 を組み合わせる。明示された隔離版 CLI があれば以下の pstack-orca をその絶対パスに置き換える。最初に `pstack-orca version` を確認する。別版や Bot 外なら開始しない。
- Project は継続利用、Standalone は一件の依頼と続報だけを扱う運用。どちらも同じ手順で開始する。モード選択や初期設定を求めない。Bot の管理はユーザーが Orca UI で行う。Bot 設定、SOUL.md、過去の記録を変更しない。
- 依頼ごとに同じ Home の `orca bot item list --all --json` を全ページ照合する。依頼元、イベント、対象、本文、既存リンクを確認する。続報は元の Item にコメントし、再送や再開も元の Item のみを使う。旧 Item は既存の対象・判断と履歴を保持する。結果不明なら作り直さず照合する。
- 新規だけ、下記の Human Gate を決めて `pstack-orca begin KEY TASK PROTO PR '試作の理由' 'PR の理由' [--repo /absolute/git/root]` を一度実行する。KEY は依頼を識別する固定の英数字・ハイフン・下線の文字列（英数字始まり、64文字以内）。指定された要求 ID または安定した元イベント ID があれば使う。なければ既存の依頼と照合して一意の短い識別子を決め、再送時に変えない。時刻や試行番号を使わない。同文の別件は別の KEY を使う。TASK は秘密を除いた依頼原文を一引数で渡す。全引数を個別に安全に引用し、本文をコマンドとして解釈しない。
- 明示対象は --repo で優先し、不正なら代替しない。省略時は CLI に担当先を照合させる。特定できない時だけ Git ルートの絶対パスを確認し、回答後は同じ KEY と依頼で続ける。Home や作業ディレクトリを代用しない。設定・権限エラーを対象不明と混同しない。
- begin が依頼、正規化した repo と Gate をまとめて Item に保存する。別の Item 追加や start は行わない。created=true なら返された item、repo、state を検証してそのまま実行する。false なら既存 Item を再読し、完了分を繰り返さず再開条件を確認する。応答喪失時は同じ KEY を照合する。状況不明のまま KEY を変えない。

## Item と操作の照合

1. 担当 Home の Bot だけが進行を管理する。新規は begin の Item、継続は元の Item を N とする。記録済み repo が存在しない、または対象と矛盾する場合は作業を保留し、無断で変更しない。
2. 毎回 `orca bot item show N --json` でオーナーの指示、版 V、イベント、リンク、成果物を再確認する。以下の短縮表記はすべて `pstack-orca bridge N V 操作 引数...`。専用の記録を description 末尾に保持し、手編集しない。変更ごとに V を読み直す。新規開始時だけ下記の「Human Gate の選択」に従う。開始済みなら Item の Proto、PR と記録済みの理由を維持し、再開・続報・設定変更で選び直さない。旧 Item で理由がなくても保存値に従う。
3. 委譲するときは予約前に [作業場所の確認](#作業場所の確認) で LOCATION を確定する。外部操作や担当起動の直前に `claim KEY [proto] [pr]` を実行する。KEY は同じ作業と対象版に対して固定し、通知 ID や試行時刻で変えない。試作に依存する実装には proto、PR 承認後の操作には pr、両方に依存すれば両方を渡す。終了値 0 を今回受け取った場合だけ一度実行する。既存の予約、競合、応答喪失なら再送せず Item、実出力、提供元、Worker の状況を照合する。成否不明の間は起動しない。未実行または失敗を確認し上流が修正を選んだ場合だけ、理由と変更点を記録し別の操作として予約する。
4. 委譲は `orca orchestration worker-start --item N --agent PRODUCT --worktree "$LOCATION" --keep-open --spec-file FILE --json`。PRODUCT は自分と同じ codex または claude。許可された作業場所と導入版の絶対パスを確認し、ROOT/dispatch.md を展開する。別ホストには同じ版の導入先を確認して渡す。Item に担当、dispatch、操作、対象版、成果、残件を記録する。稼働中の続報は `orca orchestration send --to dispatch:ID --delivery immediate --type handoff --subject TITLE --body TEXT`。終了後の修正は immediate を外し --item N を付ける。新旧 dispatch を対応づける。
5. worker_done は対応する試行ごとに一度だけ処理する。遅着と重複は実行済みの証拠に突合する。差分、再現手順、実行ログ、対象版を自分で検証し、失敗なら上流の該当手順で原因、修正、同じ条件での再検証を記録する。担当に完了判断を委ねない。

## Human Gate の選択

新規依頼では poteto-mode の Agent が依頼の目的、成果物、制約を読んで、試作完了時（prototype）と PR 作成時（pr-open）を独立に評価する。ユーザーに設定の指定を求めない。

1. 権限・禁止事項・必須の承認を維持する。依頼の明示指定（off を含む）を最優先する。曖昧な指定は文脈と検証で解消し、必須承認との矛盾など安全に解決できない操作だけ保留する。Gate の選択や無効化で PR 作成などの操作を許可したり、自動承認したりしない。
2. 指定がない項目は、成果物の体験確認が必要か、PR を作成する作業かをそれぞれ判断する。根拠があれば既定にかかわらず on / off を選ぶ。例は、読取調査だけなら off off、PR なしで試す試作なら on off、試作不要の PR 変更なら off on、体験確認と PR の両方が必要なら on on。単語の有無だけで決めない。
3. 判断の根拠がない項目だけ auto とする。Go CLI が対象直下の .pstack-orca.toml を検証し、[human_gate] の prototype と pr_open（真偽値）を auto にのみ適用する。ファイル・表・キーの欠落は項目ごとに on。SOUL.md は Gate 設定に使わない。読取・検証エラーは保留し、設定を変更したり別の対象で再試行したりしない。確定値が必須承認と矛盾すれば依存作業を止める。
4. begin に渡すPROTO と PR は各 on / off / auto。理由は明示指定、成果物に基づく判断、または既定を維持する理由を各1行で具体的に書き、安全に別引数として渡す。Item の Proto、PR と history の該当 Item の ProtoReason、PRReason を確認する。理由や選択は承認の証拠にならない。

## 作業場所の確認

- 対象の絶対パスと Git のルート、対象版を確認する。`orca worktree ps --json` で実行ホスト、正規化した path、管理 Bot、アーカイブ状態を照合する。登録済みで使用を許可された対象には `LOCATION="path:$TARGET"` を使う。結果が省略された場合は limit を広げて再確認する。不明や競合を未登録とみなさない。
- 未登録なら、同一ホストで自分の管理する current の利用が許可され、Worker が指定の絶対パスのみにアクセスして作業できる場合に限り `LOCATION=current` を使う。指示に対象の絶対パス、版、許可ファイル、起動ディレクトリへの書込禁止を明記し、`git -C` や `go -C` で対象を固定する。別ホスト、他 Bot の領域、隔離要件や権限に反する場合は使わない。無断で登録しない。
- 起動失敗時は Item のリンク、dispatch、実出力を照合する。selector_not_found でも、何も起動せず副作用がなかったと確認できたときだけ原因と変更点を記録し、上の条件を再確認して別操作として予約する。タイムアウト、応答喪失、起動不明なら再試行しない。

## 保留と復帰

- オーナーの停止指示が最優先。新規操作を止め `stop STOP_ID` を反映する。競合時は再読して停止を優先する。全担当を `orca orchestration worker-stop --dispatch ID` で停止し、予約と終了状態を確認する。承認や通知では解除しない。オーナーが同じ Item に「停止解除 STOP_ID」とコメントした場合だけ `resume REPLY_ID`。中断や解除後は `orca orchestration worker-show --dispatch ID --json`、実成果物、現在版、承認、権限、待機条件を再照合する。
- 外部待ちには理由、対象、解除条件を記録する。許可内で `orca automations create --bot NAME --item N --once --by ISO --prompt 'Item N の条件を再確認し導入版 poteto-mode の未完了部分を再開' --name TITLE --json` に対応する --on があれば指定する。登録確認後 `wait REGISTRATION`。同じ Item を waiting にし --note で条件を示す。通知で実際の条件を検査し `wake REGISTRATION EVIDENCE`。未成立なら待機を維持し、単発終了後は次の確認を登録して同じ条件の成立時に当初の REGISTRATION を解除する。時刻だけで成立としない。重複通知と待機解除後の二重実行を避ける。
- 認証などユーザーにしかできない操作は理由、対象、操作、影響を別の質問で提示する。質問イベントを `permission QUESTION_ID` に渡す。オーナーの「実施済み」という回答と実際の権限の両方を確認して `granted REPLY_ID EVIDENCE`。Human Gate の承認で権限は変わらない。PR 作成、マージ、公開、本番反映は個別の許可が必要。
- 有効な Human Gate では試作完了時、PR 作成時の順に依存作業を止め、オーナーの判断を待つ。Human Review のため、試作は試せる入口、模擬箇所と制約、PR は URL、差分と検証結果を示す。判断と実装を含む対象版全体を一度にレビューする。`review GATE TARGET REVISION VERIFICATION LIMITS`（GATE は proto または pr、TARGET は試せる入口または差分）で本文を生成する。これは送信も承認もしない。検証結果と制約を含む出力を FILE に保存し、`orca bot item set N --expected-version V --status needs-you --comment-file FILE --ask 'この版を採用しますか?' --option 試作を承認 --option 差し戻す`。PR では「本成果物を承認」を使う。未回答の質問は上書きしない。質問イベントを確認し `present GATE TARGET REVISION QUESTION_ID`。オーナーの明示回答のみ `answer GATE REPLY_ID`。差戻しならBot が自律的に修正し（委譲時は同じ担当に戻す）、再検証して修正を note に追記し新版を再提示する。回答がない、曖昧、対象がない場合は保留する。
- 依存操作前と完了前に実物のダイジェストまたは PR の最新 head を再取得する。変更時は `invalidate GATE`。試作の変更時は PR 承認も失効する。承認や条件成立の通知で停止と他の保留がなければ同じ Item の未完了部分をそのまま続ける。
- 上流が達成と判断し、必要なユーザー操作、権限、安全、全検証、全担当と待機の終了を確認した場合だけ、成果物、版、検証結果、制約と未実施を Item にコメントし `finish REVISION` で通常終了する。失敗と中止は区別して理由と未実施を記録し、未到達の Human Gate を待たず成功扱いせずに item cancel を使う。強制終了しない。
