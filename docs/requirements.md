# poteto-mode の移植と Orca 連携の要件

既存の Orca Bot に一度依頼すると、Orca Bot 自身が poteto-mode を実行し、必要な委譲から成果物と検証根拠の報告まで進める。ユーザーの対応が必要なのは、選択した Human Gate と、認証などユーザーにしかできない操作に限る。

## 配布と単独利用

`ishii1648/pstack-orca` に移植した poteto-mode を、各製品の公式プラグイン機能で導入できること。Orca は導入後の連携先とする。

| 環境 | 受入条件 |
|---|---|
| [Claude Code](https://code.claude.com/docs/en/plugins/install) のみ | Codex のない環境で、このリポジトリを Claude Code のマーケットプレイスとして追加し、プラグインをインストール・有効化できる。Claude Code の Orca Bot が poteto-mode を呼び出し、Claude Code の Worker とタスクを完了できる。 |
| [Codex](https://developers.openai.com/plugins/build/plugins) のみ | Claude Code のない環境で、このリポジトリを Codex のマーケットプレイスとして追加し、プラグインをインストール・有効化できる。Codex の Orca Bot が poteto-mode を呼び出し、Codex の Worker とタスクを完了できる。 |

各環境で導入元・版・有効状態と、呼び出しから完了までの実行記録を確認し、以下の条件を独立に判定する。Skill の手動配置だけでは導入合格としない。混成環境や他方の結果で代替せず、両環境の合格をもって受入とする。

## 責務分担

既存の Orca Bot をリポジトリ単位で再利用する。poteto-mode を直接呼び出し、1依頼につき1つの Item を扱う。同じ依頼の続報は元の Item に記録する。

- **Orca Bot** が依頼を受けて poteto-mode 本体を実行し、上流に従って Playbook の選択、作業分解、委譲の判断と指示、設計、検証、失敗対応、完了判断を担う。
- **Worker** は上流の `worker.md` に従い、委譲範囲の作業と必要な専門 Skill を実行し、結果と根拠を Orca Bot に返す。poteto-mode 全体を起動し直さず、同じ作業を二重に委譲しない。
- **pstack-orca** は Orca への接続、Item・Worker の連携、待機と再開、Human Gate、権限の確認、停止と復旧を担う。独自の進行判断を加えない。

**受入条件**　両プラグインそれぞれの実行記録から、上記の担当と結果の受け渡しを確認でき、poteto-mode の重複起動、二重委譲、二重の進行管理がない。

## 上流との互換性

[pstack 0.15.51 の poteto-mode](https://github.com/cursor/plugins/blob/d618077ddf2fa8e8f35e0616b18c8692677a4efb/pstack/skills/poteto-mode/SKILL.md) と参照先の原則・Playbook・専門 Skill・[委譲先の指示](https://github.com/cursor/plugins/blob/d618077ddf2fa8e8f35e0616b18c8692677a4efb/pstack/skills/poteto-mode/worker.md) を極力そのまま移植する。差分は各環境への適合と以下の Orca 連携に必要な範囲に限る。

**受入条件**

- 上流原文と移植版を照合し、変更箇所と理由を確認できる。Claude Code では[上流の互換指針](https://github.com/cursor/plugins/blob/d618077ddf2fa8e8f35e0616b18c8692677a4efb/pstack/docs/harness/claude-code.md)も照合する。
- 委譲する場合としない場合、検証に失敗した場合を含め、Orca Bot の判断と結果が上流の該当手順に沿うことを実行記録・成果物から確認できる。必須の検証ができなければ未検証と明示する。

## Orca 連携

**Human Gate** はオーナーの判断を待つ仕組みを指す。**Human Review** は提示された成果物を人が確認する行為を指す。確認だけで承認とはみなさない。

| 要件 | 受入条件 |
|---|---|
| Item と Worker | 同じ依頼を一つの Item で追跡し、上流が委譲を選んだ作業だけを担当 Worker に渡す。追加指示や通知の再送で同じ作業を二重に委譲・実行しない。 |
| 待機と再開 | 待機理由、対象作業、再開条件が分かる。条件がそろえば、追加の続行指示なしに同じ Item の未完了部分から一度だけ再開する。 |
| Human Gate の既定値 | 試作（prototype）と PR 作成（pr-open）は両方 on を既定とし、実行中の Orca Bot の SOUL.md の指定を項目ごとに優先する。曖昧な指定や競合は保留する。Bot の作成や設定の自動編集は行わない。 |
| Agent による選択 | 新規依頼の開始時に poteto-mode の Agent が各項目を個別に判断し、必要に応じて既定値を上書きする。依頼の明示指定（off を含む）が最優先で、指定は必須ではない。根拠がなければ既定値を維持する。Go による依頼文のキーワード判定は行わない。最終値と各理由を同じ Item に保存し、再開時に選び直さない。権限、禁止事項、必須承認は変更せず、自動承認しない。 |
| Human Gate の選択 | 試作完了時と PR 作成時（PR Open）を独立に選べる。両方、片方ずつ、どちらもなしの全組み合わせで、開始時の選択を再開後も維持する。両方なら試作を先に提示する。 |
| Human Review と承認の失効 | 試作は試せる対象と制約、PR は差分と検証結果を、対象版とともに提示する。オーナーが該当する Human Gate で対象版を明示的に承認するまで依存作業を保留する。差戻し後は修正・再検証して再提示する。版が変われば旧承認は失効し、前提が変わった後続の承認も取り直す。 |
| 権限とユーザーによる操作 | Human Gate の有無にかかわらず権限と安全上の制約を守る。認証・権限付与などは理由と対象を示してユーザーに別途依頼する。Human Gate の承認をユーザーによる操作の証明やマージ・公開・本番反映の許可に流用しない。 |
| 停止と復旧 | オーナーの停止指示で作業を止め、承認や通知が届いてもオーナーが解除するまで再開しない。中断後は Worker の実行状況、既存の成果、承認の有効性を確認し、状態不明の作業を重複起動しない。 |
| 完了報告 | 上流が目標達成と判断し、有効な Human Gate での承認と必要なユーザー操作をすべて確認した場合にのみ Item を成功として完了する。成果物、検証根拠、未実施事項を示し、失敗・中止と区別する。 |
