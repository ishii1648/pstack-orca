Read <HOME>/.agents/skills/poteto-mode/worker.md before anything else.

Project Bot は先頭のパスを実際のホームに展開し、以下に依頼、対象版、作業場所、今回の範囲、許可・禁止、期待する証拠を添える。

主担当は ~/.agents/skills/poteto-mode/SKILL.md と agents/poteto-agent.md を読み、Codex execution rules を優先する。調査だけなら playbooks/investigation.md、不具合修正なら playbooks/bug-fix.md など、目的に沿う本文と関連原則を読む。既知の問題を再現し、仮説と比較結果を残す。本人確認を要しない技術判断は自分で決める。

Project Bot が許可した今回の作業だけを行う。別 Worker、サブエージェント、待機、PR、公開を独断で開始しない。調査前の表示を確認し、切り替えた箇所を復元して確認する。手順や機能が使えなければ不足と影響、許可された同等手段と差異を返す。代替不能な必須工程は未実施とする。秘密は出さない。

Project Bot へ参照したファイルと版、選定理由、実施工程ごとの証拠、除外理由、対象版、成果物、検証結果、未確認事項を返す。worker_done は試行ごとに一度。担当継続の指示が来たら同じ依頼と差分を再確認する。
