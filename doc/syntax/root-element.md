# Root Element (`hy-root`)

`hy-root`属性を持つ要素は、`base_html`に0個または1個だけ存在します。

| 個数 | 説明 |
| - | - |
| 0個 | `base_html`全体がテンプレートとなり、他のテンプレートの子要素としては利用できません。 |
| 1個 | `hy-root`を持つ要素以下がテンプレートとなり、他のテンプレートの子要素として利用できます。 |
| 2個以上 | `ErrMultipleRoot`が発生します。 |

`base_html`はparse時に厳密なhtmlドキュメントに変換されるため、`hy-root`属性を持つ要素がない場合でも、必ずしも`base_html`の最上位の要素がRoot Elementになるとは限りません。