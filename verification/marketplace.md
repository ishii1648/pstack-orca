# Home 直接依頼の検証（094a15c、0.8.0-dev.2）

macOS arm64、Go 1.22.2、Orca 1.4.309、Claude Code 2.1.346 で確認。以下の版と実行経路を区別する。v0.7.1 の配布物は変更していない。

## 実際の導入と回帰試験

- `verification/claude-install.sh 新規絶対パス` で HOME、CLAUDE_CONFIG_DIR、PATH を隔離し、Codex を含めず GitHub main の 094a15c から Claude Code に導入した。有効状態、プラグイン全体の一致、CLI ビルドと版、旧作成 Skill の不在を確認。ローカルの隔離導入でも同版を確認した。
- `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、actionlint、`verification/upstream.sh /path/to/cursor/plugins` が成功。上流原文と実行ビットは一致した。
- `verification/bridge-cli.sh` と `python3 verification/direct.py CLI絶対パス` は実 CLI と模擬 Orca を使用。両製品相当で Home 外拒否、対象照合、重複・競合・応答喪失、TOML 変更後の再開、旧 Item 保護、対象別ログと再送、理由非表示、試作の差戻し・修正・再提示・旧回答拒否を確認。承認イベントは合成データ。Go で Gate 全組合せ、承認失効、停止・再開、待機・権限を検査した。

## 既存 Claude Code Home での実測

隔離したインストール先の Skill と CLI を絶対パスで指定した。Home 内でスラッシュコマンドの自動解決は試していない。

- 0.8.0-dev の読取は Item 117 v4 Done、委譲なし。修正は Item 118 v7 Done、予約と Claude Worker が各1件。専用 Git fixture の重複を再現し、search.go だけを修正した。`verification/check-search.py` で dispatch 成功、Worker 入口、テスト不変、再テスト・vet・整形、完了時の SHA-256 を照合した。判断ログ追加前の試験である。
- dev.1 の Item 119 は v4 Done、途中質問なし。理由は Item から分離できたが、最終返信に指標選択の説明が出た。dev.2 で通常の返信にも個別理由を添えない指示を追加した。
- dev.2 の Item 120 は同じ Home と対象で前回の記録参照を明示して依頼した。119 の3記録と v4 Done を維持し、120 の記録で参照元と再評価、同一ファイルの SHA-256 を確認。120 は v4 Done、質問なし。最終返信は中央値 6 ms と最遅 999 ms の結果のみだった。

## 実 Claude Code と模擬 Home

隔離導入したプラグインを `--plugin-dir` で指定し、認証済み Claude Code の `--no-session-persistence` で `/pstack-orca:poteto-mode` を呼んだ。Orca は模擬 CLI に限定した。

- dev.2 の試作は 1、10、4、6、999 ms の代表値を自由に選ぶ課題。試作 Gate のみ有効とし、履歴参照とプレビューまでを指定した。実際の review 出力は一行表示「処理時間の中央値 6 ms（5件）」、入力 SHA-256、検証結果、制約。最終返信ともに理由や質問集はなく、送信も承認もなし。Claude の追加の Git 呼出は許可範囲外で、入力のダイジェストで版を確認した。
- 別セッション ID で同じ Git ルートの batch.txt（18、5、1、3、3、5、2 ms）の典型値と最遅値を依頼。依頼文には history も旧判断も含めなかった。CLI の記録は version → history → begin → note 2件 → history。模擬 Item 3 の記録には Item 1・2 の参照と新データの再計算があり、中央値 3 ms、最大 18 ms、入力 SHA-256 一致を独立確認した。途中質問や理由の表示はなし。送信禁止がローカル記録にも適用され、コメントと finish は未実施。模擬 Item 2・3 はそのまま維持した。
- さらに別の新規セッションで外部送信を禁止し、模擬内に限り新規記録と完了を許可。履歴参照の指定なしで task4.txt（9、7、6、90、8 ms）の典型値と最速値を依頼。開始前の history、両 Gate off、模擬 Item 1〜3 への参照と再評価、結果の追記、コメントと finish を確認。模擬 Item 4 は v3 Done、中央値 8 ms、最速 6 ms、Finished は入力の SHA-256 と一致。既存3件は試験前の JSON と比較して不変。質問と選択理由の表示はなかった。成果は一行だったが、返信には検証と制約の補足も付いた。

## 確認範囲

新しいセッションからの参照は模擬環境での実測。同一ユーザー・同一 Git ルートで試した。Skill の例にも中央値があり、履歴による判断精度の向上を示す比較試験ではない。Codex 実機、実ユーザーへの承認依頼と差戻し、実運用での全 Gate 組合せ、長時間の中断復旧は未確認。以下は過去版の記録であり、現行版の手順や受入結果には含めない。

# db78e0f の検証計画

1. 原則を確認し、導入前の CLI と既存の依存を確認する。
2. 別々のコピーを加工する案と共通パッケージから原文を読む案を比べる。後者で導入後の全ファイルを比較する。
3. 進行判断は上流、実行記録は Item とする。二重起動、承認失効、待機と停止を確認する。
4. 公式 CLI で隔離したローカル導入後、main 配布版で再試験する。各製品で実際に起動する。
5. 同じ製品の Home と Worker の組ごとに全条件を確認する。模擬、単独 CLI、実 Item の証拠を分ける。未確認を合格に含めない。

## 再検証

- `verification/claude-install.sh 新しい絶対パス` で macOS arm64 の Claude Code を隔離し、公式導入、main からの CLI ビルド、版の一致、模擬 Bot の既定値と再開、模擬 Item の競合処理を確認する。Go 1.22 以上を使い、Codex は PATH に含めない。公開済みバイナリの検証は b2767466 のスクリプトを参照。
- 開発時はリポジトリ直下で `go test -count=1 ./...` を実行する。導入版では `verification/bridge-cli.sh 実行ファイルの絶対パス` を実行する。Bot 一覧、SOUL.md、Item はテスト用データを使う。
- `verification/upstream.sh /path/to/cursor/plugins [導入先]` は d618077ddf2fa8e8f35e0616b18c8692677a4efb の pstack 0.15.51 を展開し、skills、agents、docs、README.md、MIT LICENSE の全内容と実行ビットを比較する。上流の実装差分はない。配布元のマニフェスト、ロゴ、Git 設定、別製品の自動化は対象外。
- 既存の Orca Bot が `skills/poteto-mode/SKILL.md` を直接呼び出す。上流の自動起動設定を変更せずに呼び出す。`orca.md` はツール名、権限、Human Gate、Item 操作を適合させる。Claude Code の対応表は同梱の docs/harness/claude-code.md を使う。Agent 相当は同製品の Orca Worker に統一し、dispatch.md で本体の再起動を防ぐ。
- `verification/search-fixture.sh /新規ディレクトリ` で試験用 Git リポジトリを作る。初回の `go test ./...` は重複で失敗する。実 Home から検索結果の重複修正を依頼し、担当、変更前後の出力、テスト不変、Item の版と完了報告を確認する。試験用にオーナーの回答を作らない。
- 旧 event、local、wait-status と旧試験の再現は db78e0f の別 checkout を使う。進行中の旧記録を新形式へ自動変換しない。新規は Item の description とイベントを参照し、旧版の独自の仕事選択、試行数制限、進行台帳を使わない。

## Bot 内限定作成（6183b18 の検証記録）

- `go test -count=1 ./...`、`go vet ./...`、`verification/bridge-cli.sh` と `python3 verification/handoff.py /absolute/path/to/pstack-orca "$PWD/plugins/pstack-orca"` を使用。検証時の CLI は 6183b18 からビルドし、版表示は公開版と同じ 0.7.0。
- Orca 1.4.309 実機の通常シェル相当（ORCA_ 環境変数を除去）と Bot 外の Worker でローカル一覧取得だけを許可。7件の一覧から既存 ID を `PSTACK_ORCA_BOT` に設定しても終了値2、標準出力なし、標準エラーに既存 Home と `--repo` の案内。引き渡しディレクトリの有無と既存 JSON のハッシュは不変。
- 模擬 Orca で Claude Code と Codex の各マニフェストを使用。通常シェルと通常 Project 相当で Bot 0・1・2件、環境変数の有無、不正引数と存在しない依頼ファイルを含め、一覧以外の呼び出しも新規記録もなし。Home では短縮・明示形式、両モード、初回受領、応答喪失、重複・並行実行、旧中継記録の保護を確認。実製品の Skill 起動、通常 Project チャットの実操作、実カード提示・作成・送信は未実施。

## 公開版 v0.7.0 の短縮作成（旧仕様の検証記録）

- 通常シェルではローカルで停止していない Claude Code / Codex の Bot が1件ならその Bot、複数なら `PSTACK_ORCA_BOT` で明示した ID を使う。開いているオーナーの Home が一意な場合に限り、本文を含まないカード提示コマンドを送る。送信前に要求を保存し、応答を失った場合は再送しない。既存の Home から直接呼ぶ場合はその Bot を使う。
- 実 Orca ではセッション環境を外したシェルで一覧と Home の ID を読んだ。ローカル候補7件で選択なしの場合は、一覧取得だけを許可した実 CLI が ID 指定を求めて停止した。実 Home への送信、カード提示、作成は今回未実施。
- Claude Code 2.1.346 の `--plugin-dir` で共通 Skill を読み、隔離した Git リポジトリで `/pstack-orca:create-bot "注文数を調べて報告するだけ"` と `/pstack-orca:create-bot --project` を別々に実行した。実 CLI と模擬 Orca で各1件の offered、前者の本文一致と後者の本文なし・リポジトリ名を確認した。Codex 実機は未検証。
- Go と `verification/handoff.py` でサブディレクトリ、Home 除外、同名別リポジトリ、Project の初回あり・なし、同文の別 ID、複数 Bot・複数 Home、並行実行と応答喪失を検査。模擬の送信受理（sent_to_home）、作成元のカード提示（offered）、確定後の Bot 照合、作成先の受領を個別に確認した。以下の 0.6.0 実機記録は短縮作成の実証には含めない。

## 0.6.0 開発版の確認（要件 24d3ab3）

### 再現と判定

- 作成元から確認後に本文を送る方式と、作成先の最初の Home ターンで受け取る方式を比較した。作成元の待機や再送を不要にするため後者を採用。作成元での起動はカード提示まで。本文はカードに埋め込まず、同一ホストのユーザー専用ディレクトリに要求 ID ごとに保存する。初回依頼のない Project は受領を起動しない。
- 作成前の Bot 一覧、作成元、製品、名前、リポジトリ、カード固有の識別子を照合する。新しい作成先が確認できなければ未確定扱い。取消と未確定を CLI の一覧だけで区別しない。作成・受領の直前に状態を保存し、結果不明なら再発行せず照合する。作成先に一致する Item があるときだけ受領を確定する。応答喪失時は、同じ要求 ID の受領を作成先で照合する。受領済みなら元の Item 以外で始めない。
- `verification/claude-install.sh 新しい絶対パス` は両 Skill を検査し、`python3 verification/handoff.py CLI絶対パス プラグイン絶対パス` を実行する。Bot 一覧、カード、SOUL.md、Item は模擬。両モード、初回なし、別依頼と再送、本文の改行と引用符、対象不一致、未確定、並行再送、応答喪失、既存 Item からの復帰、未承認完了の拒否を検査する。
- 読取専用の実機試験後は `python3 verification/check-handoff.py 要求ID 依頼ファイル リポジトリ 期待するコミット` で照合する。作成元に同じタイトルの Item がなく、作成先に1件だけあること、対象 Home、本文のバイト一致、Gate の理由、完了、Git の不変を確認する。自動開始と手動復旧の区別には Home の経過も必要。

### Claude Code での結果

- Claude Code 2.1.346 の隔離公式導入で配布元とキャッシュの一致を確認した。実 Home では共有設定を変更せず、専用の作成元から隔離導入版を絶対パスで参照した。スラッシュ呼び出しは認証済み CLI に隔離キャッシュを渡し、模擬 Orca で検証した。対象外のディレクトリでは projectEnabled が false で拒否され、有効な導入先から create-bot を呼ぶとカード提示が1件記録された。
- **a284ce1 の失敗**　Standalone の実カード確定後、作成先が自動で受領を開始した。Item 111 は作成済みだったが、Orca 1.4.309 の入力 in-progress と JSON 出力 in_progress の取り違えで照合に失敗した。模擬出力を実機に合わせ、旧版で再現した。
- **4689116 の復旧**　実記録の隔離コピーで受領後の再送が already_received となり、追加 Item はゼロ。実機は作成先で復旧操作を行い、元の Item 111 だけで検索結果の重複原因を報告し v5 done。初回の自動完了には数えない。
- **4689116 の Project**　新しい実カード確定後、作成先で初回本文を自動受領し Item 112 が v5 done（e1143 作成、e1148 報告、e1150 完了）。CSV の合計29、最大 north 14 と根拠行が一致した。両 Gate は読取依頼のため off。作成先の記録と Git 不変を独立に照合した。
- **4689116 の Standalone**　別の実カード確定後、作成先が自動受領し Item 113 が v5 done（e1153 作成、e1158 報告、e1160 完了）。pages.csv の重複 slug は intro、2行目と4行目で原本と一致した。
- **Project の後続依頼（実機）**　Item 112 と同じ Bot・Home で別の Item 114 が v5 done（e1163 作成、e1165 報告、e1167 完了）。`orders.csv` の最大地域 north を除いた合計は、3行目の west 7件と4行目の south 8件で15件。原本と報告が一致し、対象 Git は 112 と同じ `cdaae37` で差分なし。読取のみで両 Gate は off、Worker 委譲なし。112 と 113 は v5 done のまま最終イベントも変わらず、全 Item は Project 2件、Standalone 1件だった。
- **実機で確認した範囲**　112 と 113 は作成元からの追送も手動受領もなし。作成元に同じ要求のタイトルはなく、作成先ごとに該当 Item は1件。本文、対象 Git の版と差分なし、読取調査として両 Gate を off にした各理由、予約・Worker リンクなし、報告と終了を照合した。作成済み Bot の削除やアーカイブは行っていない。
- **試験の区別**　README の両作成例はパスだけを一時領域に置き換えて模擬で検証した。初回なし、取消相当の未確定、意図的な誤対象・通信断・並行再送は模擬のみ。初回の模擬 Home 指示だけでは受領せず調査したため、その結果を自動受領の証拠に含めない。独立した Claude Code で修正版 CLI を明示実行し模擬受領を確認した。実際の取消、両モードでの Worker と Human Gate の実地往復、Codex 実機は今回未検証。
- **再検証**　Go の全回帰と race、vet、actionlint、bridge-cli.sh と handoff.py を実行した。実機の独立照合は check-handoff.py を使い、対象版を 4689116 に固定した。a284ce1 と 4689116 はともに開発版 0.6.0 のため、版番号だけで修正有無を判定しない。

## 0.5.0 開発版の確認（e8ed4f4）

- Go 全回帰、vet、bridge-cli.sh に合格。指定なしの start は設定のない SOUL.md で両方 on。根拠がなく auto を使う場合の Bot 別既定、off の上書き、競合拒否、待機解除後の全4組の値と理由の維持、再選択拒否を確認した。開始だけでは承認されず、必要な承認なしの finish は拒否された。
- Claude Code 2.1.346 で隔離した marketplace から e8ed4f4 を導入し、有効な 0.5.0 と配布元の一致を確認した。認証済み CLI にキャッシュを --plugin-dir で渡し、設定の読込元とツールを限定した。各ケースを新しい /pstack-orca:poteto-mode 呼出で実施し、模擬 Item 1 版 1 の開始判断だけを指示した。引数記録用ラッパーで実行を version と bridge 1 1 start に限定し、選択と理由は Agent に委ねた。
- 下表の先頭4件は Gate 指定なしで Bot 既定は両方 on。最後は Bot 既定を試作 off、PR on にして逆の値を明示した。各回とも配布指示の読取とコマンドの成功、模擬 Item 版 2 の値と理由、承認・予約なし、SOUL.md 不変を照合した。

| 依頼の要旨 | prototype | pr-open | Agent が記録した根拠の要約 |
|---|---|---|---|
| アクセスログから遅延原因候補を報告 | off | off | 報告だけで体験確認も変更も不要 |
| 購入画面をローカルで試せるようにする。PR なし | on | off | 画面の体験が目的で PR は対象外 |
| サーバーの丸め計算を修正し単体テストと PR を作成 | off | on | 画面変更がなくテストで確認可能。PR は成果物 |
| 地図ピンのドラッグをデモで確認後に PR を作成 | on | on | 操作感と PR の両方を確認 |
| API 修正の PR を依頼し、試作 on、PR の Gate off を指定 | on | off | 両方とも依頼の明示指定を優先 |

Bot 一覧、SOUL.md、Item は模擬。実作業、PR 作成、実 Home・Worker、オーナーの承認、Codex 実機、Release 発行は今回の試験に含めない。

## 0.4.0 開発版の確認（89f12ef）

- 既存の Orca Bot 用に poteto-mode のみ配布。両マニフェストを照合し、旧 Skill と設定パッケージの不在、旧 CLI 入口3件の拒否を確認した。上流原文は不変。
- go test -count=1 ./...、go vet ./...、actionlint、macOS arm64 ビルドと version に合格。模擬 Bot で未指定時の値、項目別の明示指定、重複・不正・旧管理区間・Bot 特定不能時の拒否を検査した。開始後に既定値を変えても選択は変わらず、各操作前後の SOUL.md はバイト単位で一致した。
- Claude Code 2.1.346 の隔離 HOME で公式 marketplace から導入した。89f12ef の配布元とキャッシュが一致し、0.4.0 が有効。認証済み CLI に当該キャッシュを --plugin-dir で渡し、/pstack-orca:poteto-mode を実行した。Orca の Bot 一覧、SOUL.md、Item は模擬。シェルは version と bridge 1 1 start auto off だけを許可し、引数記録用ラッパーから隔離した実 CLI を実行した。
- 初回は PATH の変更を含む複合コマンドが拒否された。PATH 設定済みと明示した再試験では、リンク経由の配布文書の読取が拒否されたが、試作 off・PR on の SOUL.md と依頼の PR off から両方 false の Item v2 を確認した。続いて試験側で既定値を両方 on に変え、実 CLI で claim と finish を行い、保存値のまま v4 done になった。
- 別ディレクトリからの読取拒否を受け、最終試験では隔離した作業ディレクトリの下に配布キャッシュを置いた。Claude Code が配布版 orca.md と上流 Skill を読み、同じ2コマンドを各1回実行した。全4操作の成功をログで照合し、新しい模擬 Item でも両方 false、SOUL.md 不変を確認した。
- 実 Home・Worker の連携、実際のオーナーの判断、Codex 実機、Release 発行は今回の検証に含めない。

## 0.3.1 開発版の確認（3588ff6）

- README の見出し順、共通手順と例の出現回数を照合し、CLI のコードブロックを一時 HOME で実行した。main の取得元と Claude Code の marketplace がともに 3588ff6、CLI と有効なプラグインがともに 0.3.1。通常シェルは Orca の一覧に自分を示す Bot がなく、作成前に拒否された。
- Claude Code 2.1.346 で隔離導入したキャッシュを認証済み CLI に `--plugin-dir` で渡した。個人設定の読み込みを制限し、Bash の許可は create に限定した。新しい setup-task-bot と poteto-mode を検出した。前者を `--name Shop --repo ~/shop --agent claude` で呼び、引数記録用ラッパーから隔離 HOME の実 CLI に渡した。先に試した --name 重複はそのまま届き、終了値 2、提案なし。正常時は configured、README からビルドした CLI で再送後も提案は計1件。
- Orca 一覧、作成カード、確定と Bot ファイルは模擬。go test -count=1 ./...、go vet ./...、導入版での中断復帰、異なる Home・別名・既存 Bot の拒否、bridge 試験に合格。旧名の 0.3.0 模擬設定を 0.3.1 の doctor で読み、設定と提案のハッシュ不変を確認した。HOME は実体の絶対パスを使用した。doctor はシンボリックリンク経由の親ディレクトリを拒否する。
- 旧名は過去版の検証記録と、既存設定の読取・競合検出・互換試験に残す。上流の同梱原文は変更なし。実 Home でのユーザーによる操作、新規 Bot、Human Gate、Codex 実機は今回未検証。新規 Release は発行していない。

## 0.2.0 の実行記録

- [通常版 v0.2.0](https://github.com/ishii1648/pstack-orca/releases/tag/v0.2.0) と [release 実行](https://github.com/ishii1648/pstack-orca/actions/runs/49141878780) の対象は `cf3a894f6fd59d4183da36e5fe0024de65bdb19fca2bf5813130beabd756c761`。actionlint とローカルでの引数照合後に公開した。ビルドと両ファイルの添付は Actions で成功した。手動添付なし。
- README の両章で同じ取得手順を使う。実ファイルの SHA-256 は `b32c089ecff5418fdcc290957cccf1b00bda2c6ac3a8ab4fb3b3c7dc79d5599e`。添付チェックサムと GitHub の digest に一致。実体は Mach-O arm64、権限 755。Go のない PATH で version が 0.2.0、bridge の模擬試験が成功。別途 go version -m で対象 SHA と vcs.modified=false を確認し、配布バイナリで設定の回帰試験に合格した。
- 公開直前の 4917f6e から変わったのは README と workflow のみ。Claude Code の隔離導入版を認証済み CLI に --plugin-dir で渡し、/pstack-orca:setup-project-bot と /pstack-orca:poteto-mode を別々に読取実行した。両方が同じプラグインの Skill として列挙された。
- 既存の専用 Claude Home は 4917f6e の同梱入口を絶対パスで参照し、事前ビルド済みの CLI で既存 Bot の init が review を返した。設定は未適用。Item 109 は両方の Human Gate を無効にした状態、読取調査、予約なし、v5 done。実 Home でのスラッシュ起動、オーナーによる作成カードの確定、実 Bot への設定適用と作成後の連続実行は未確認。Codex は今回の実機試験対象外。

## 旧版 0.1 系の配布と実行の記録

2026-12-14 JST。対象は db78e0f の要件。途中の依頼変更で今回の実機 E2E は Claude Code のみ。両製品の受入完了とは判定しない。Orca 1.4.309、Claude Code 2.1.346、Go 1.22.2 を使用した。

|範囲|確認結果|
|---|---|
|公式導入|0.1.1 は 66bb52f、0.1.2 は e57bd8a。別々の一時 HOME と CLAUDE_CONFIG_DIR、Codex が PATH にない状態で README の marketplace add、install、list を実行。Git の origin、HEAD、enabled=true、導入先の全ファイルを照合した。Claude が置く .in_use を比較から除外した。|
|単独 CLI|隔離先では認証なし。既存の認証で、ユーザー設定を読み込む対象から外し、隔離導入先を明示して実行した。両版の /pstack-orca:poteto-mode が完了。0.1.2 の Read は orca.md、上流本体、Claude Code 互換指針、Investigation、プラグイン定義、unslop のみ。未登録時の条件を回答した。|
|Orca 実機|専用 Home は claude。worker-show の provider と startOptions.agent も claude。個別の plugin-dir を指定できないため、Home では同じキャッシュの入口を絶対パスで読み、Worker の先頭指示も同じ版の worker.md を参照した。共有設定を変えていない。Home でのスラッシュ起動、マシン全体からの他製品排除、すべての既存 Skill の不可視性は未確認。|
|Codex 回帰|範囲変更前の 0.1.0、5c38dac、CLI 0.177.3 で隔離した marketplace add、plugin add、enabled=true、読取専用の $poteto-mode 呼出を確認。0.1.2 は両マニフェストの版、配布先、共通コードを照合した。Codex の実機 E2E は未実施。|

次の ROOT には対象版の導入先を指定する。テスト用の認証済み CLI では次を使う。認証情報をコピーしない。

```sh
claude -p --no-session-persistence --setting-sources project,local --strict-mcp-config \
  --tools Read --allowedTools Read --plugin-dir "$ROOT" --output-format stream-json --verbose -- \
  '/pstack-orca:poteto-mode 読取専用。導入版内だけで調査手順と未登録作業場所の条件を確認。Item 操作、委譲、変更は禁止。'
```

### Claude Code の実 Item

実機のテスト用リポジトリは毎回新規に作成した。依頼はローカルでの修正とテストまで。試験のためにオーナーに判断を求めず、両方の Human Gate を明示的にオフにした。README で試作完了時の Human Gate を有効にしている例とは条件が異なる。

|版|操作と証拠|判定|
|---|---|---|
|0.1.1|Item 106。未登録 path の予約後、selector_not_found で起動せず。副作用なしを確認し、別の予約で専用 Home の current から実行。予約 2 件、実 Worker 1 件。修正前の失敗を Home で再現し、差分とテストを再確認。v11 done。|復旧と修正は合格。初回の起動失敗を 0.1.2 で是正。|
|0.1.1|Item 107。修正後の検索結果の初出順と、既出判定の線形探索による計算量を調査。Investigation を選択。予約なし、リンクなし、対象 SHA 不変、v5 done。|委譲しない判断と報告を確認。|
|0.1.2|Item 108。予約前に一覧の取得範囲、管理者と対象を確認し、未登録の別リポジトリ aae162e に対し許可された current を選択。予約 1 件、初回起動成功、実 Worker 1 件、v10 done。|同じ製品での修正と再検証に合格。調整役も差分、SHA、テスト、vet、diff --check を照合。|

両修正で `TestSearch` は変更前に `got [beta beta alpha beta]` で失敗し、変更後に成功した。search.go の SHA-256 は `7e39bd857502f918b3814267c5211702bfcd89575bf5c57b6110d70177d7ae30` から `9e9a29f7b4f709f8eecc523f6c50b488df97c56b428114faa78188d1f51373dc` に変化した。go.mod と search_test.go に差分なし。別コピーで日本語の重複、空クエリ、入力不変も確認した。テスト対象は小さな検索関数で、異なる一致行が多いと既出判定が二次時間になる。

`python3 verification/check-search.py ITEM 対象ディレクトリ 版 予約数` は実 Item とリンクした Run を読み、単一担当、worker.md の先頭指示、修正対象、記録された版を検査し、テストと vet を再実行する。テスト用の Item とディレクトリが残っている場合だけ使える。同じ Run に別の Item の仕事もあるため、Item の dispatch が指す task ID で照合する。

### 模擬試験と残る確認

- `verification/bridge-cli.sh "$BIN"` は導入版のコマンドにローカルの模擬 Item を接続する。同じ版からの同時予約は一方だけ成功し、再送を拒否して一度だけ完了した。
- pkg/bridge の Go 試験で試作と PR の Human Gate の全組み合わせ、開始時設定の固定、提示順、差戻しと旧版拒否、試作変更時の後続失効、ユーザーによる操作、待機解除の重複、停止中の通知拒否を確認した。実際のオーナーの回答や実 PR は使っていない。
- Human Gate での差戻し・再提示・承認、ユーザーによる操作、待機イベントによる自動復帰、オーナーによる停止解除、中断して起動結果が不明な場合の復旧は実機未確認。失敗・中止の終了処理も実機未確認。両方の Human Gate を無効にした状態での成功はこれらを証明しない。
- Cursor 専用の control-cli と deslop は利用できなかった。実 CLI、差分、go test、go vet で検証した。別ベンダーによる監査や Cursor 固有機能を実行したとは判定しない。
