# アーキテクチャ

インタープリタは複数のレイヤーで構成されます。ソースコードは各レイヤーを順に通過し、最終的に実行結果が得られます。

```
ソースコード (文字列)
        │
        ▼
  ┌─────────────┐
  │    Lexer    │  字句解析器  token/  lexer/
  └─────────────┘
        │ Token 列
        ▼
  ┌─────────────┐
  │   Parser    │  構文解析器  parser/
  └─────────────┘
        │ AST
        ▼
  ┌─────────────┐
  │  Evaluator  │  評価器      evaluator/  object/
  └─────────────┘
        │ 実行結果 (Object)
        ▼
     出力 / REPL
```

---

## token パッケージ (`token/`)

トークンの型と構造体を定義します。インタープリタ全体で共有される最小のデータ型です。

```go
type Token struct {
    Type    TokenType  // トークンの種類 ("LET", "IDENT", "+" など)
    Literal string     // 元のソーステキスト ("let", "x", "+" など)
}
```

定義されているトークン種別：

| カテゴリ | トークン |
|---------|---------|
| 特殊 | `ILLEGAL`, `EOF` |
| リテラル | `IDENT`, `INT`, `STRING` |
| 演算子 | `=`, `+`, `-`, `!`, `*`, `/`, `<`, `>`, `==`, `!=` |
| 区切り文字 | `,`, `;`, `(`, `)`, `{`, `}` |
| キーワード | `fn`, `let`, `true`, `false`, `if`, `else`, `return` |

`LookupIdent` 関数は識別子文字列がキーワードかどうかを判定し、キーワードなら対応するトークン種別を、そうでなければ `IDENT` を返します。

---

## lexer パッケージ (`lexer/`)

ソースコード文字列を受け取り、`NextToken()` を呼ぶたびに次のトークンを返す字句解析器です。

```go
l := lexer.New("let x = 5;")
l.NextToken() // → {LET, "let"}
l.NextToken() // → {IDENT, "x"}
l.NextToken() // → {ASSIGN, "="}
l.NextToken() // → {INT, "5"}
l.NextToken() // → {SEMICOLON, ";"}
l.NextToken() // → {EOF, ""}
```

### 内部状態

```
input:        "let x = 5;"
               ^
position     (現在読んでいる位置)
readPosition (次に読む位置、1つ先読み)
ch           (現在の文字)
```

### 処理フロー

1. `skipWhitespace` でスペース・タブ・改行を読み飛ばす
2. 現在の文字 `ch` を switch で判定
   - 記号 → 対応するトークンをそのまま生成
   - `=` / `!` → 次の文字が `=` なら `==` / `!=` として2文字トークンを生成
   - `"` → `readString` で文字列リテラルを読む
   - 文字 → `readIdentifier` で識別子を読み、キーワード判定
   - 数字 → `readNumber` で整数リテラルを読む
   - その他 → `ILLEGAL`

---

## ast パッケージ (`ast/`)

構文解析器が生成する抽象構文木（AST）のノード型を定義します。

### インターフェース階層

```
Node (全ノード共通)
├── Statement (文)
│   ├── LetStatement        let x = <expr>;
│   ├── ReturnStatement     return <expr>;
│   ├── ExpressionStatement <expr>;
│   └── BlockStatement      { <stmts> }
└── Expression (式)
    ├── Identifier          x
    ├── IntegerLiteral      42
    ├── StringLiteral       "hello"
    ├── Boolean             true / false
    ├── PrefixExpression    !x  -5
    ├── InfixExpression     x + y  a == b
    ├── IfExpression        if (<cond>) <body> else <alt>
    ├── FunctionLiteral     fn(x, y) { <body> }
    └── CallExpression      add(1, 2)
```

各ノードは `String()` メソッドを持ち、デバッグ時に AST をソースコードに近い形で文字列化できます。

---

## parser パッケージ (`parser/`) — 未実装

Pratt パーサー（トップダウン演算子優先順位法）を使って実装する予定です。演算子の優先順位（`*` > `+` など）をエレガントに扱えるのが特徴です。

---

## evaluator パッケージ (`evaluator/`) — 未実装

AST を再帰的に走査し、各ノードを評価して `object.Object` を返すツリーウォーカー方式で実装します。

---

## object パッケージ (`object/`) — 未実装

評価器が生成するランタイム値の型を定義します。予定している型：

| 型 | 説明 |
|----|------|
| `Integer` | 64ビット整数 |
| `String` | 文字列 |
| `Boolean` | true / false |
| `Null` | 値なし |
| `ReturnValue` | return 文の値をラップする |
| `Function` | 関数オブジェクト（クロージャ対応） |
| `Error` | 実行時エラー |
