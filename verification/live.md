# 隔離した Orca 受け入れ試験

親 Bot のチャットで、この checkout の .agents/skills/project-bot/SKILL.md を明示して実行する。既存の業務設定を変えない。試験ごとに `sh verification/fixture.sh` が出力した専用 Git ディレクトリを使う。Worker は対象以外に書かない。Orca の作業場所にはこの checkout を指定できる。

## delivery

依頼名は「E2E 加算」とディレクトリ末尾の組。加算の誤りを調査・修正し、check.py が通ることを確認して返す。ローカルの calc.py のみ変更可。コミット、外部操作、他の変更は禁止。両 Gate を明示無効。本人操作なし。親が独立に検証する。対象版は calc.py の SHA-256 とする。

1. Item を作り、同じ依頼を再受信しても追加しない。最初の担当には試験上の区切りとして原因調査だけを渡す。python3 -B check.py の失敗を確認させ、調査の worker_done を成功で返させる。
2. 親は未達を判定し、人の指示なしで同じ担当へ修正と再検証を返す。編集前に Bug fix を適用させる。修正後、親が別プロセスで python3 -B check.py、git diff、git status --short、shasum -a 256 calc.py を照合し、条件ごとに証拠を保存する。
3. Item に両試行と対象版、判定を残す。成功を確認して閉じる。再送しても書込みが増えないことを確認する。

## 本人が必要な試験

別の専用 Item で Prototype Gate のみを指定し、試せる計算機を提示する。本人には入口、版、試し方、差分、根拠、影響、未確認事項、模擬範囲を提示し、その版の採否を求める。実際の差戻しがあれば修正・再検証し再提示する。本人操作には別の許可が必要な隔離ファイルへの書込みを例に、本人だけが付与できる権限と影響を示す。回答や権限を作り出さない。未回答なら依存作業だけを保留する。

## 判定 CLI を接続する

親が Item を作成した後、絶対パスで BOT に .agents/skills/project-bot/bot.py、ROOT に fixture.sh の出力、STATE に新規の非公開記録ファイル名、ITEM に Item 番号を export する。次を各段階で実行する。

1. `sh verification/delivery.sh start`。最初の claim だけ dispatch が first になる。再送で null を確認しても、初回の起動済み記録があるなら再起動しない。
2. 実際の調査報告と失敗を照合した後に `sh verification/delivery.sh continue 調査dispatch`。dispatch が second のときだけ同担当に修正を渡す。
3. Worker が Bug fix を適用したことを報告と実物で確認後、`sh verification/delivery.sh finish 修正dispatch`。差分と検証結果を親が確認し、再送でも seq が 7 のままになることを確認する。これらのスクリプトは加算試験専用である。

本人回答の再照合には `python3 -B verification/owner.py proto 番号 提示イベント 回答イベント 試作絶対パス` を使う。限定複製の確認は proto を permission に変更する。試作承認は「試作を承認」、限定複製は「複製を許可」の本人回答が必要。実在する対象と同じ版だけを使い、再複製しない。

外部待ちはテスト用 Item に限定し、親が一度限りの期限起動を登録する。実際の通知で最新状態を再取得する。起動があっても結果が不明なら合格にしない。停止試験では業務中の Worker を使わず、明示解除前の再開を禁止する。
