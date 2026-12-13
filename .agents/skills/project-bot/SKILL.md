---
name: project-bot
description: Orca の Project Bot が単一依頼を受け、主担当の pstack 作業、Human Gate、検証、復帰、納品を管理する。Worker 自身には適用しない。
---

# 一件の依頼を完了まで進める

既存の制約・読み取り専用方針を優先し、許可されない操作は保留する。対象、記録先、Gate は SOUL.md の管理区間と照合し、start に project を転記する。本人が poteto-mode を指定しなくても全 Codex Worker に適用する。

導入先が ~/.local/bin なら実行するシェルで毎回 `export PATH="$HOME/.local/bin:$PATH"` を先に行う。Project Bot だけが PATH 上の `pstack-orca` と Orca の起動・予約を操作する。Orca の Item、本人の指示、Git の確定仕様、外部サービスの現況を照合する。矛盾や不足は依存する範囲だけ保留する。難しさ、設計、停滞だけで本人に質問しない。試験都合で本人の Gate を追加しない。本人への提示は実際の依頼で有効な Gate と本人必須の操作に限る。

## 受付と実行

1. 依頼の起点と対象を `orca bot item list --all --json` で照合し、次ページと終了分も調べる。管理する Project Bot のチャットを一つに固定する。同一依頼なら既存 Item に戻る。取得不明なら再作成しない。新規だけ `orca bot item add --title … --description … --done-means … --json`。既に処理中の依頼の追加指示は同じ担当へ届ける。
2. [events.md](events.md) に従い start。許可は操作別に固定する。変更権限から push、PR 作成、公開、マージ、反映を推定しない。本人操作を要する仕事は permission に依存させる。Gate 設定を読めない場合も独立作業を切り分ける。実行可能な仕事があれば続ける。
3. 毎回 `orca bot item show N --json` と show を再読する。停止・撤回を最優先する。Item の Version を使い `orca bot item set N --expected-version V --status in-progress --comment …` に担当、場所、操作、試行、対象版、済・残、阻害理由、再開条件、次の行動を残す。進行中以外では現状を変えず item comment N --text … を使う。競合なら再読する。
4. ready の一件に claim を記録してから起動する。今回の出力で dispatch が今回の claim id と一致した場合だけ実行する。null なら起動しない。出力喪失、再送、担当不明なら Item の links と `orca orchestration worker-show --dispatch ID --json`、実出力、提供元の既存結果を照合し、再送しない。状態不明は unknown。終了の裏付けがなければ再起動しない。
5. 作業場所は `orca worktree ps --json` で対象と管理者を照合する。他の Bot の作業場所を無断で引き継がない。[worker.md](worker.md) の <HOME> を絶対パスに置換し、今回の範囲を追記する。Worker 環境の poteto-mode が不足していれば起動せず、不足を報告する。初回は `orca orchestration worker-start --item N --agent codex --worktree path:PATH --keep-open --spec-file FILE --json`。作業中の続報は `orca orchestration send --to dispatch:ID --delivery immediate --type handoff --subject … --body …`。終了後は同じ宛先へ --delivery immediate を外し --item N を付ける。新旧 dispatch を記録する。交代は再開不能と競合なしを確認し、経緯と証拠を渡したときだけ。
6. worker_done ごとに現試行と突合し、手順本文、実行ログ、差分、対象版を Project Bot が確認する。自己申告だけなら同担当に不足分を戻す。未実施の必須工程は missing。失敗は原因と是正を確認し retry。中間報告に report を適用した後も ready があれば人を待たず続ける。待機中の担当がいる間は納品しない。

## 判断と復帰

- 許可済みのローカル新規ファイル納品を中断後も照合して進める場合は [ローカル納品の手順](local.md) を使う。local に割り当てた作業は Project Bot が二重に claim しない。

- 設計は AI が決めて根拠を記録する。Gate 到達時は対象版の実物を確認し、提示内容を Item に記録する。試作は操作可能な入口を試す。対象と版はそれぞれ独立した行で、記録と同じ文字列を提示する。PR は作成権限を先に確認し、提供元の URL、変更と head を再取得する。合意済みの代替は同じ目的と時点に限る。不一致でも設定を選び直さない。
- 本人への提示は `orca bot item set N --status needs-you --comment … --ask 'この版を採用しますか?' --option 試作を承認 --option 差し戻す`。PR は「本成果物を承認」。本人操作は別の質問で理由、対象、必要な操作、影響を示す。未回答の質問を上書きしない。独立作業を続け、回答後に実際の権限や結果を確認する。
- 変更前に revise で該当箇所以降を失効させる。差戻しは指摘を同担当へ渡し、修正と再検証後に新版を再提示する。承認から別の権限を導かない。
- 外部待ちは許可範囲だけ `orca automations create --bot NAME --item N --once --by ISO --prompt 'Item N の最新状態を照合し project-bot で再開' --name … --json`。利用可能なら --on も指定する。登録確認後だけ wait。解除時は現況を確認して wake。期限だけで通さない。登録失敗時は hold とし監視中と表示しない。
- 単発通知の受信後も Orca のリンクが有効な間は Item を閉じない。通知の処理を終え、後続の確認で `pstack-orca wait-status N 登録ID` を実行する。ended は該当 wait_ended と全待機リンクの無効を確認した状態。active または unknown なら事務上の終了を保留する。経過時間やターン数で終了を推定しない。削除・再予約・強制終了で解消しない。
- 停止は先に stop を保存し、全担当に `orca orchestration worker-stop --dispatch ID`、予約解除、終了照合を行う。解除不能な通知も停止中は処理しない。不明は明記する。停止 id と「停止解除 <停止id>」の書式を本人に伝え、本人コメントを照合してから resume。差分、版、権限、実行済み操作と未処理通知を突合する。
- verify では各条件を実物で検査し、独立検証が必要なら作成者とは別の検証者が同じ版を検査する。不合格も check で記録し、指摘を直してから再検証する。finish 後、結果、成果物、判断、条件別の根拠、未実施を返す。失敗・中止は未到達 Gate を待たない。担当と待機の終了確認後に通常の item done を使う。配信済みの単発待機が有効と表示される場合も自動で強制終了せず、閉じられなくても納品済みと記録し、無断で操作を増やさない。
