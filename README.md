# Project Bot で一件の依頼を進める

Orca の親 Bot が [要件](docs/requirements.md) に従い、主担当の調査報告を受けても残作業があれば同じ担当に戻す。親は [project-bot](.agents/skills/project-bot/SKILL.md) を使い、条件ごとの証拠と本人の判断を照合する。

## 導入

1. macOS または Linux に Python 3.9 以降、Git、Orca CLI と Codex 版 pstack を用意する。親のチャットから `orca bot item list --json`、担当側で `test -r ~/.agents/skills/poteto-mode/SKILL.md` を確認する。検証用シェルには jq も使う。
2. この checkout を保持する。専用 Bot の依頼文に下の文を添え、パスを絶対パスにする。プロジェクトスキルを認識する環境では `$project-bot` でも指定できる。既存の設定ファイルの上書きは不要。
3. 親は `umask 077` で非公開の記録先を作る。例として `mkdir -p "$HOME/.local/state/pstack-orca"` を使える。親だけが [イベント](.agents/skills/project-bot/events.md) を入力する。Item の記録と食い違えば影響範囲を保留する。

> この依頼とその続報・完了通知・本人回答・待機解除で /absolute/path/.agents/skills/project-bot/SKILL.md を読み、Orca の親として適用する。対象、許可、禁止、完了条件と Gate は以下の依頼に従う。

これは親が実行するスキルで、常駐サービスは不要。CLI は記録と判定を担当する。作業の隔離、証拠の内容、許可、停止の本人確認、Worker 起動と外部操作の照合は親が担う。未設定の Gate は保留となる。適用値の設定元を最初に確認する。

## 試験

```sh
python3 -B verification/e2e.py
python3 -B verification/interrupt.py
sh verification/local-request.sh
```

e2e.py は非公開の一時領域で CLI を繰り返し起動する。回答試験には隔離した Orca 代役を使う。interrupt.py は試験専用の子プロセスだけを中断し、[ローカル納品の再開](.agents/skills/project-bot/local.md) と別ジョブの完了を確認する。local-request.sh はローカル Git の変更依頼文と差分を作り、対象版と保存先を返す。ホスト上に PR を作らない。実機は [実施手順](verification/live.md) を使う。

[条件別の結果と未確認事項](verification/results.md) を参照。追加試験には `python3 -B verification/settings.py` と `python3 -B verification/failure.py` を使う。完了した加算試験は `python3 -B verification/replay.py "$STATE"` で元の Item と成果物を照合できる。Python の assert を有効にし、試験用の新規一時領域を使う。
