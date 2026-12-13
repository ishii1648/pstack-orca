# db78e0f の検証計画

1. 原則を確認し、導入前の CLI と既存の依存を確認する。
2. 別々のコピーを加工する案と共通パッケージから原文を読む案を比べる。後者で導入後の全ファイルを比較する。
3. 進行判断は上流、実行記録は Item とする。二重起動、承認失効、待機と停止を確認する。
4. 公式 CLI で隔離したローカル導入後、main 配布版で再試験する。各製品で実際に起動する。
5. 同じ製品の Home と Worker の組ごとに全条件を確認する。模擬、単独 CLI、実 Item の証拠を分ける。未確認を合格に含めない。

## 再検証

- `go test -count=1 ./...` で任意の Bot 初期設定を確認する。プラグインは初期設定 CLI に依存しない。
- `GOWORK=off go -C plugins/pstack-orca test -count=1 ./...` で配布単位の状態遷移を検査する。導入後は同じコマンドのパスをプラグインのキャッシュに替える。
- `verification/upstream.sh /path/to/cursor/plugins [導入先]` は d618077ddf2fa8e8f35e0616b18c8692677a4efb の pstack 0.15.51 を展開し、skills、agents、docs、README.md、MIT LICENSE の全内容と実行ビットを比較する。上流の実装差分はない。配布元のマニフェスト、ロゴ、Git 設定、別製品の自動化は対象外。
- `skills/poteto-mode/SKILL.md` は一つだけ公開する入口。上流の自動起動設定を変更せずに呼び出す。`orca.md` はツール名、権限、Gate、Item 操作を適合させる。Claude Code の対応表は同梱の docs/harness/claude-code.md を使う。Agent 相当は同製品の Orca Worker に統一し、dispatch.md で本体の再起動を防ぐ。
- `verification/search-fixture.sh /新規ディレクトリ` で試験用 Git リポジトリを作る。初回の `go test ./...` は重複で失敗する。実 Home から検索結果の重複修正を依頼し、担当、変更前後の出力、テスト不変、Item の版と完了報告を確認する。試験用に本人回答を作らない。
- 旧 event、local、wait-status と旧試験の再現は db78e0f の別 checkout を使う。進行中の旧記録を新形式へ自動変換しない。新規は Item の description とイベントを参照し、旧版の独自の仕事選択、試行数制限、進行台帳を使わない。
