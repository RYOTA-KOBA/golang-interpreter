# Go でインタプリタを作るメリット・デメリットと他言語との比較

---

## Go を選ぶ理由

このプロジェクトでは Go でインタプリタを実装しています。なぜ Go が選ばれているのか、またどんな点が向いていないのかを整理します。

---

## Go のメリット

### 1. 静的型付けによる安全性と補完

Go はコンパイル時に型チェックが行われるため、ASTノードや Objectの型の不一致を早期に検出できます。

```go
// コンパイル時にエラーが分かる例
func Eval(node ast.Node, env *object.Environment) object.Object {
    // node が ast.Node インターフェースを満たすことが保証される
}
```

インタプリタのコードは「ASTノードを受け取り、Objectを返す」という型の流れが明確になるため、IDEの補完も効きやすく、リファクタリング時の安心感があります。

### 2. インターフェースが設計を自然に誘導する

Go のインターフェースは **duck typing** に近い柔軟さを持ちながら、型安全です。`ast.Node` や `object.Object` のような共通インターフェースを定義することで、型スイッチ（type switch）を使った明快な評価ロジックが書けます。

```go
switch node := node.(type) {
case *ast.IntegerLiteral:
    return &object.Integer{Value: node.Value}
case *ast.InfixExpression:
    // ...
}
```

これは「ノードを追加するたびに、コンパイラが実装漏れを警告してくれる」設計になっています。

### 3. テストが標準で充実している

`go test` コマンドとテーブル駆動テスト（table-driven tests）は Go の慣用句です。Lexer や Parser のような確定的な変換処理には非常に相性がよく、入出力のペアを大量に定義してテストできます。

```go
tests := []struct {
    input    string
    expected string
}{
    {"1 + 2", "3"},
    {"!true", "false"},
}
for _, tt := range tests {
    // ...
}
```

### 4. ゴルーチンによる並列処理の可能性

将来的にインタプリタが並列評価（Goroutines）やバックグラウンドでの GC、並列テスト実行などを行いたい場合、Go は標準でその仕組みを持っています。他言語ではスレッドライブラリの学習コストが必要なケースが多いです。

### 5. シングルバイナリで配布できる

完成したインタプリタを `go build` するだけで、依存関係ゼロの実行バイナリが生成されます。ユーザーは Go のインストール不要で実行できます。

```bash
go build -o monkey main.go
./monkey  # どのLinux/Mac/Windowsでも動く
```

### 6. 標準ライブラリだけで十分

このプロジェクトが使っているのは `fmt`, `strconv`, `bufio`, `strings` など、外部ライブラリ不要の標準パッケージのみです。依存関係の管理（バージョン衝突など）の心配がありません。

---

## Go のデメリット

### 1. ジェネリクスの表現力がまだ限定的

Go 1.18 以降でジェネリクスが導入されましたが、Haskell や OCaml のような型クラス（型システムで振る舞いを抽象化する機能）には及びません。例えば「あらゆるリテラル型に共通する `evaluate` を型安全に定義する」ような抽象化には、インターフェースや型スイッチで代替する場面があります。

### 2. パターンマッチングがない

Rust や Haskell では `match` / `case` 式で型とデータの分解を同時に行えますが、Go では型スイッチと手動のフィールドアクセスを組み合わせる必要があり、コードが長くなることがあります。

```go
// Go: 型スイッチ + フィールドアクセス
case *ast.InfixExpression:
    left := Eval(node.Left, env)
    right := Eval(node.Right, env)

// Rustのイメージ（参考）: パターンマッチでネストを分解
// if let Infix { left, right, op } = node { ... }
```

### 3. GC（ガベージコレクタ）による一時停止

Go はGCを内蔵しており、大量のASTノードやObjectを短時間で生成するインタプリタではGCの一時停止（STW: Stop The World）が影響することがあります。高性能なインタプリタ（例: CPython の後継を目指す実装など）では、この点が課題になることがあります。

### 4. エラー処理が冗長になりやすい

Go では例外（Exception）がなく、関数は `(result, error)` のペアを返すのが慣例です。評価器内でエラーを伝播させる際、

```go
result := Eval(node.Left, env)
if isError(result) {
    return result
}
```

のような記述を毎回書く必要があります（Rust の `?` 演算子のような糖衣構文がありません）。

---

## 他言語との比較

インタプリタを実装するためによく使われる言語と、Go との違いを比較します。

### Python

| 項目 | Python | Go |
|------|--------|-----|
| 型付け | 動的型付け | 静的型付け |
| 書きやすさ | 非常に高い（コードが短い） | 中程度 |
| 実行速度 | 遅い（インタプリタの上でインタプリタを動かす） | 速い |
| テスト | `unittest` / `pytest` | `go test`（標準） |
| 配布 | Python インストール必要 | シングルバイナリ |

**Pythonが向いているケース**: プロトタイプ・教育用途・コードの短さを重視するとき。

```python
# Python での AST ノード例（シンプルに書ける）
class InfixExpression:
    def __init__(self, left, op, right):
        self.left, self.op, self.right = left, op, right
```

### Rust

| 項目 | Rust | Go |
|------|------|-----|
| 型付け | 静的型付け + 所有権システム | 静的型付け + GC |
| パターンマッチング | 強力（`match` + enum） | 型スイッチのみ |
| メモリ安全性 | コンパイル時保証（GCなし） | GCによる保証 |
| 学習コスト | 高い（所有権・借用の概念が必要） | 低〜中程度 |
| 実行速度 | 最速クラス | 高速 |

**Rustが向いているケース**: 高性能・GCレイテンシが許容できない・システムプログラミングに慣れているとき。

```rust
// Rust での評価（パターンマッチが強力）
match node {
    Node::Integer(n) => Object::Integer(n),
    Node::Infix { left, op, right } => {
        let l = eval(left);
        let r = eval(right);
        eval_infix(op, l, r)
    }
}
```

### TypeScript / JavaScript

| 項目 | TypeScript | Go |
|------|-----------|-----|
| 型付け | 静的型付け（トランスパイル後はJS） | 静的型付け |
| ユニオン型 | 強力（`type Node = Literal \| Infix \| ...`） | インターフェースで代替 |
| 実行環境 | Node.js / ブラウザ | ネイティブバイナリ |
| エコシステム | npm（広大） | 標準ライブラリ中心 |

**TypeScriptが向いているケース**: ブラウザ上で動かしたい・フロントエンドエンジニアに馴染み深い・ユニオン型で ASTを表現したいとき。

```typescript
// TypeScript での AST ノード（ユニオン型が自然）
type Expression =
    | { kind: "integer"; value: number }
    | { kind: "infix"; left: Expression; op: string; right: Expression };
```

### Haskell / OCaml

| 項目 | Haskell/OCaml | Go |
|------|--------------|-----|
| 型システム | 代数的データ型 + パターンマッチ | インターフェース + 型スイッチ |
| 関数型スタイル | ネイティブサポート | 可能だが冗長 |
| 学習コスト | 非常に高い | 低〜中程度 |
| 実用事例 | Haskell: GHC, OCaml: Flow(Facebook) | Go: 多数のプロダクション事例 |

**Haskell/OCamlが向いているケース**: 学術的な実装・型システムの表現力を最大限活かしたいとき。

```haskell
-- Haskell: ADTとパターンマッチが完璧にフィットする
data Expr = Lit Int | Add Expr Expr | Neg Expr

eval :: Expr -> Int
eval (Lit n)   = n
eval (Add l r) = eval l + eval r
eval (Neg e)   = negate (eval e)
```

### C / C++

| 項目 | C/C++ | Go |
|------|-------|-----|
| 速度 | 最速 | 高速 |
| メモリ管理 | 手動（malloc/free） | GC |
| 開発速度 | 遅い | 速い |
| 安全性 | 低い（バッファオーバーフロー等） | 高い |

**C/C++が向いているケース**: 最大のパフォーマンス追求・既存のC資産との統合が必要なとき。

---

## どの言語を選ぶべきか

```
目的                          おすすめ言語
────────────────────────────────────────────────
学習・理解のため               Go, Python
高性能なプロダクション実装       Rust, C++
関数型プログラミングの探求       Haskell, OCaml
ブラウザ上で動かしたい          TypeScript
既存システムとの統合            その言語に合わせる
```

**Go の立ち位置**: 学習用から実用まで幅広くカバーしつつ、「シンプルで読みやすいコードを書ける」という点でインタプリタ実装の入門として非常にバランスが取れています。Thorsten Ball の著書 *Writing An Interpreter In Go* が広く読まれているのも、この使いやすさが理由の一つです。

---

## まとめ

| 観点 | Go の評価 |
|------|---------|
| 学習コスト | ⭐⭐⭐⭐ 低い（シンプルな言語仕様） |
| 型安全性 | ⭐⭐⭐⭐ 高い（コンパイル時エラー） |
| パフォーマンス | ⭐⭐⭐⭐ 高い（GCありだが十分速い） |
| コードの明快さ | ⭐⭐⭐⭐ 高い（型スイッチが読みやすい） |
| 配布のしやすさ | ⭐⭐⭐⭐⭐ 最高（シングルバイナリ） |
| 表現力（型システム） | ⭐⭐⭐ 中程度（Rust/Haskellに劣る） |

Go は「書きやすく、テストしやすく、配布しやすい」という点でインタプリタ実装に向いています。Rust ほどの型表現力はありませんが、それが逆に学習の障壁を下げ、「インタプリタの本質」に集中できる環境を提供しています。
