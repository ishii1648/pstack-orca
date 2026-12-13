# 受け入れ計画

> 旧版の記録です。以下のコマンドは db78e0f の checkout 用です。現行版は[配布版の検証](marketplace.md)を参照してください。

基準は b1d3b45 の docs/requirements.md。リポジトリには要件だけがある。従来案の未追跡ファイルは使わない。

1. 受付、実行、復帰を別プロセスから再現する。Project Bot の記憶だけに頼る案では、再送と中断を区別できない。Item 単位のイベントと現在値を同時保存する案を採る。
2. 依頼には目的、対象、成果物、権限、制約、オーナー、固定した Human Gate、検証条件を持たせる。Project Bot が一つの記録を更新し、担当は証拠だけを返す。作業は名前、依存条件、試行、成果物、検証結果を持つ。提示は Human Gate、対象、版、提示番号、回答を持つ。
3. 標準入力のイベントを一度だけ反映し、実行可能な作業と保留理由を返す。旧版、同時更新、誤承認を拒否する。Orca の Project Bot が起動と通知を担う。
4. 実機の別 Item で調査報告だけの成功を受け、同じ担当へ戻し、Project Bot が成果物を再検査する。オーナーの回答待ちと自動試験は分ける。独立検証者は同じ Git 版を使う。

|試験|対象|期待値|
|---|---|---|
|delivery|TASK-01〜03、PSTACK-01〜03、AUT-01〜03、VERIFY-01〜04、NFR-01〜03|再送で担当を重ねない。自己申告、欠落、旧版、自己審査では完了せず、根拠と対象版が揃えば納品する。|
|matrix|GATE-01 上から1〜3、GATE-02 1〜4、AUT-04|4通り、明示無効、階層別の優先、再開時の固定、任意試作、合意した代替、対応なしの保留と独立作業を確認する。|
|decisions|GATE-03〜05 各1〜4、HUMAN-01〜03|試せる試作、ローカルの変更依頼、提示順、無効回答、差戻し、修正版、後続失効、権限不変、ユーザーによる操作を確認する。|
|recovery|REC-01〜04、AUT-03、NFR-03、VERIFY-04|停止優先、解除、外部待ち、遅着と二重送信、再試行上限、失敗と中止を確認する。|

## ローカルの中断・外部待ち試験

対象は一つの非公開ディレクトリ。Project Bot の start 記録に仕事別の入力名、期待する SHA-256、出力名、必要な手順、待機期限を固定する。任意コマンドの再実行は避ける。作成を許可した新規ファイルだけを扱う。実行者は同じ記録のロック下で、試行に紐づく保管ファイルと出力の同一性を検査する。

1. 予定と実際の設定ファイルを分ける。開始後に設定ファイルを書き換え、再開時も固定した値を使うことを確認する。
2. 最初の成果物作成後、報告保存前に専用子プロセスを終了する。別プロセスに記録パスだけを渡す。既存成果物の再利用と残件の実行、遅着・重複後のファイル同一性を確認する。
3. 別のローカルジョブが計算結果を確定するまで保留し、ジョブの実完了で残件を実行する。期限、別の内容、取消しは合格の根拠にしない。
4. 隔離先の必須手順欠落、Human Gate の対象不在、任意試作の実行を確認する。オーナーの回答、外部サービス、既存の Worker を使わない。

## Go 版の再検証

`ca2fd06` の追跡対象を基準にする。旧版の通常試験、中断、設定、失敗を隔離コピーで実行し、同じ試験の起動先を Go の実行ファイルに切り替えて比較する。旧版の実行環境は移行時の比較に限る。

- `go test -count=1 ./...` は CLI をビルドし、別プロセスから起動する。`PSTACK_ORCA_TEST_BIN` に絶対パスを設定すれば導入済みバイナリを使う。実機の Orca に接続しない。
- [状態と競合](https://github.com/ishii1648/pstack-orca/blob/db78e0f/verification/e2e_test.go)、[Human Gate と待機](https://github.com/ishii1648/pstack-orca/blob/db78e0f/verification/gate_test.go)、[子プロセスの中断](https://github.com/ishii1648/pstack-orca/blob/db78e0f/verification/interrupt_test.go)、[旧記録と検証補助](https://github.com/ishii1648/pstack-orca/blob/db78e0f/verification/live_test.go) を確認する。旧記録は ca2fd06 に合成の start を渡した [JSON](https://github.com/ishii1648/pstack-orca/blob/db78e0f/verification/testdata/legacy.json) で、実際の回答を含まない。
- `go run ./verification local-request` はローカルの bare Git に対する変更依頼文と差分を生成し、版と作業場所を出力する。ホスト上の PR は作成しない。
- 実機は [Project Bot 用手順](https://github.com/ishii1648/pstack-orca/blob/db78e0f/verification/live.md) を使う。実機の記録と模擬試験の結果を区別する。
