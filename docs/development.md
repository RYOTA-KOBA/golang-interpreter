# 開発ガイド

## セットアップ

Go 1.21 以上が必要です。

```bash
git clone https://github.com/RYOTA-KOBA/golang-interpreter.git
cd golang-interpreter
```

モジュールはすでに初期化されています（`go.mod` が存在します）。

---

## よく使うコマンド

```bash
# すべてのパッケージをビルド
go build ./...

# すべてのテストを実行
go test ./...

# 特定のテストだけ実行
go test ./lexer/ -run TestNextToken

# 静的解析
go vet ./...

# テストの詳細出力
go test ./... -v
```

---

## ディレクトリ構成

```
golang-interpreter/
├── token/          トークン型定義
├── lexer/          字句解析器（実装済）
├── ast/            AST ノード型（実装済）
├── parser/         構文解析器（未実装）
├── evaluator/      評価器（未実装）
├── object/         オブジェクトシステム（未実装）
├── repl/           REPL（未実装）
├── docs/           このドキュメント群
└── go.mod
```

---

## 実装の進め方

### 次のステップ: Parser

`parser/` パッケージを新規作成します。Pratt パーサーを使って AST を構築します。

```bash
mkdir parser
touch parser/parser.go
touch parser/parser_test.go
```

Parser が満たすべき契約：

```go
// Parser はトークン列を受け取り、*ast.Program を返す
p := parser.New(lexer.New(input))
program := p.ParseProgram()

// パースエラーは p.Errors() で取得できる
for _, err := range p.Errors() {
    fmt.Println(err)
}
```

### その次: Object システム

```bash
mkdir object
touch object/object.go
```

各ランタイム値は `object.Object` インターフェースを実装します。

```go
type ObjectType string

type Object interface {
    Type() ObjectType
    Inspect() string
}
```

### その次: Evaluator

```bash
mkdir evaluator
touch evaluator/evaluator.go
touch evaluator/evaluator_test.go
```

`Eval(node ast.Node, env *object.Environment) object.Object` という関数シグネチャで実装します。

### 最後: REPL

```bash
mkdir repl
touch repl/repl.go
```

`Scanner` で標準入力を1行ずつ読み、Lexer → Parser → Evaluator を通して結果を表示します。

---

## テストの書き方

各パッケージにテーブル駆動テストを書きます。

```go
func TestLetStatements(t *testing.T) {
    tests := []struct {
        input    string
        expected int64
    }{
        {"let x = 5; x;", 5},
        {"let x = 5 * 5; x;", 25},
    }

    for _, tt := range tests {
        result := testEval(tt.input)
        testIntegerObject(t, result, tt.expected)
    }
}
```

レイヤーごとにテストを書くことで、バグの発生箇所を素早く特定できます。

---

## ドキュメント

`docs/` ディレクトリ内のドキュメント一覧：

| ファイル | 内容 |
|---------|------|
| [overview.md](overview.md) | プロジェクト概要・目的・現在の実装状況 |
| [architecture.md](architecture.md) | 各レイヤーの詳細設計 |
| [language-spec.md](language-spec.md) | 実装する言語の文法と意味論 |
| [development.md](development.md) | このファイル（開発ガイド） |
| [what-is-interpreter.md](what-is-interpreter.md) | インタプリタ入門ガイド（ゼロから理解する） |
| [implementation-status.md](implementation-status.md) | 各パッケージの詳細な実装状況と次のステップ |
| [go-for-interpreters.md](go-for-interpreters.md) | Go でインタプリタを作るメリット・デメリット・他言語比較 |
