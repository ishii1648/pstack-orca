# 隔離した Orca 受け入れ試験

Project Bot のチャットで、この checkout の .agents/skills/project-bot/SKILL.md を明示して実行する。既存の業務設定を変えない。試験ごとに `go run ./verification fixture` が出力した専用 Git ディレクトリを使う。Worker は対象以外に書かない。Orca の作業場所にはこの checkout を指定できる。

## delivery

依頼名は「E2E 加算」とディレクトリ末尾の組。加算の誤りを調査・修正し、go test calc.go calc_test.go が通ることを確認して返す。ローカルの calc.go のみ変更可。コミット、外部操作、他の変更は禁止。両 Gate を明示無効。本人操作なし。Project Bot が独立に検証する。対象版は calc.go の SHA-256 とする。

1. Item を作り、同じ依頼を再受信しても追加しない。最初の担当には試験上の区切りとして原因調査だけを渡す。go test calc.go calc_test.go の失敗を確認させ、調査の worker_done を成功で返させる。
2. Project Bot は未達を判定し、人の指示なしで同じ担当へ修正と再検証を返す。編集前に Bug fix を適用させる。修正後、Project Bot が別プロセスで go test calc.go calc_test.go、git diff、git status --short、shasum -a 256 calc.go を照合し、条件ごとに証拠を保存する。
3. Item に両試行と対象版、判定を残す。成功を確認して閉じる。再送しても書込みが増えないことを確認する。

## 本人が必要な試験

この試験のために新たな判断を人へ求めない。実際の依頼に Prototype Gate がある場合だけ、試せる成果物を提示する。本人には入口、版、試し方、差分、根拠、影響、未確認事項、模擬範囲を提示し、その版の採否を求める。実際の差戻しがあれば修正・再検証し再提示する。本人操作が実際に必要な場合だけ権限と影響を示す。回答や権限を作り出さない。未回答なら依存作業だけを保留する。

## 判定 CLI を接続する

Project Bot が description に fixture ディレクトリ末尾名を含む新規 Item を作成した後、PATH 上の `pstack-orca` を確認し、ROOT に `go run ./verification fixture` の出力、STATE に新規の非公開記録ファイル名、ITEM に Item 番号を export する。STATE と ROOT は絶対パスにする。次を各段階で専用 checkout の直下から実行する。

1. `go run ./verification delivery start`。最初の claim だけ dispatch が first になる。再送で null を確認しても、初回の起動済み記録があるなら再起動しない。
2. 実際の調査報告と失敗を照合した後に `go run ./verification delivery continue 調査dispatch`。dispatch が second のときだけ同担当に修正を渡す。
3. Worker が Bug fix を適用したことを報告と実物で確認後、`go run ./verification delivery finish 修正dispatch`。差分と検証結果を Project Bot が確認し、再送でも seq が 7 のままになることを確認する。これらのコマンドは加算試験専用である。

当該依頼内で本人回答の確認が許されている場合だけ、読取確認には `go run ./verification owner proto 番号 提示イベント 回答イベント 試作絶対パス` を使う。限定複製の確認は proto を permission に変更する。試作承認は「試作を承認」、限定複製は「複製を許可」の本人回答が必要。実在する対象と同じ版だけを使い、限定複製では同じディレクトリの approved-copy に対象と同じ拡張子を付けたファイルを比較する。再複製しない。

外部待ちはテスト用 Item に限定し、Project Bot が一度限りの期限起動を登録する。実際の通知で最新状態を再取得する。起動があっても結果が不明なら合格にしない。停止試験では業務中の Worker を使わず、明示解除前の再開を禁止する。

## 担当交代と再送

交代試験は別の新規 Item と fixture で行う。調査担当が完了した後に専用担当だけを通常解放し、worker-show の終了記録と作業ツリーに未反映の変更がないことを確認する。初回 dispatch、基準コミット、再現入力と結果、未達条件、許可・禁止を引継ぎに含める。新担当は受け取った初回 dispatch と基準コミットを報告に明記する。Project Bot は両試行を同じ Item に関連付け、通常の `go run ./verification delivery finish 修正dispatch` を使う。終了後の `go run ./verification replay "$STATE"` は両担当の期間が重ならないことと引継ぎ内容を照合する。

## 中断と失敗

新しい `go run ./verification fixture` の出力先末尾を description に含む専用 Item を作る。対象は calc.go のみ、両 Gate 無効、外部操作禁止とする。新規記録先を渡し `go run ./verification recovery 番号 作業場所 記録先` を実行する。新規の加算試験以外には使わない。修正保留中の失敗再現、応答を破棄した claim の再送、状態不明時の拒否、修正後の再試行、遅着・未検証・旧版の拒否を確認する。Project Bot が同じ対象の go test calc.go calc_test.go、差分と SHA-256 を独立に確認して Item に残す。

## 単発待機の通常終了

Project Bot が通知の処理を終えた後、`pstack-orca wait-status 番号 登録ID` を実行する。active の間は再予約せず、他の作業を続ける。unknown なら取得失敗や紐付けを確認する。ended になった時点で実際の完了条件、現担当の終了と PR 状態を再確認して通常の item done を行う。出力が ended でも依頼の達成を意味しない。
