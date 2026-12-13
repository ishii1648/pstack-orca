# Project Bot の記録形式

Project Bot だけが管理するローカル領域に Item ごとに一つの JSON を置く。別ホストで同時に管理しない。Item にパスと要点を記録し、ファイルが失われたら Item と実行記録から照合するまで再実行しない。秘密、認証情報、生ログは入れない。

`pstack-orca event /private/path/item-80.json` に一件の JSON を標準入力する。出力は現在値と history。読取は `{"op":"show"}`。変更には op、再送でも同じ文字列 id、直前の seq を at として渡す。初回は 0。event の終了値 2 は反映なし。出力喪失時は show と実行記録を照合する。再送で過去の id があれば副作用を繰り返さない。

```json
{"op":"start","id":"request-80","at":0,"item":80,"owner":"owner","goal":"加算を直す","scope":"隔離ディレクトリ","product":"calc.go","allow":["calc.go 編集"],"forbid":["外部操作"],"checks":["sum"],"independent":true,"final":"fix","task":{"proto":false,"pr":false},"jobs":{"research":[],"fix":["research","proto"],"delivery":["fix","pr"]}}
```

- Gate は task、project、global_defaults の各オブジェクトで proto と pr を独立に解決する。例の明示無効は試験用。未設定を false とみなさない。final は検証対象を作る仕事名。省略時は jobs の記載順の最後。試作のみなら prototype_only を true にする。jobs は仕事名から前提の配列への対応。新規の依頼は循環依存を受け付けない。Gate に依存する仕事には必ずその名前を入れる。試作作成自体は proto に依存させない。提出後の仕事だけを pr に依存させる。permission が必要な場合は開始時に reason、target、action、impact、revision、question、label を記録する。question は本人操作の質問イベント、label は「許可する」「複製を許可」「実施済み」の該当する選択肢。alternatives は Gate ごとの agreement、target、when、purpose。
- claim は job。attempt はこの claim の id。report は attempt、revision、proof。proof は playbook、why、source、artifact と実証した steps の文字列配列。未実施は missing に attempt、feature、impact。retry は attempt、cause、correction、changed 真偽値。原因不変または追加一回を超えたら保留。状態不明は unknown。照合で判明した当該試行だけを処理する。
- hold は job、reason、until。unblock は job、evidence。wait は job、registration、reason、until、deadline。wake は registration、evidence、satisfied 真偽値。
- present は id に Item の提示イベントを使い、gate、target、revision、how、delta、rationale、impact、unknowns、validation を記す。proto は entry、mock、limits、pr は url、changes、tests。代替時は alternative を true にして when を付ける。提示の文脈には target と revision をそのまま独立行で含める。/tmp/ と /private/tmp/ 配下の実ファイルには内容の SHA-256 を小文字で使う。別表記を照合するのは両ディレクトリが同一で同じファイルかつ内容も一致する場合だけ。
- answer は gate、card（提示 id）、target、revision、actor（owner）、source（回答イベント）、decision（approve または return）。差戻しは feedback も必要。permission は actor、source、operation（開始時の permission と同一内容）、evidence。どちらも Orca の本人回答を読み直す。自由記述が照合できない場合は保留する。revise は job、reason、from_gate（proto または pr）。当該仕事と後続を再検証する。
- stop、resume（actor、source、reconciliation）。停止時に停止イベントの id と解除方法を伝える。解除は当該 Item の本人コメント「停止解除 <停止イベントのid>」を source に指定する。check は condition、revision、author、verifier、evidence、passed 真偽値。不合格も必ず記録し、合格のままにしない。finish は revision、result、unperformed、safety、authorized=true、safe=true。failed と cancelled は reason、unperformed。権限や証拠の実在は Project Bot が照合する。CLI は権限を付与せず、Worker の強制隔離も行わない。
