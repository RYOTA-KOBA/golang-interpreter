# 実装状況レポート

このプロジェクトで現在何ができて、何がまだできないかを正確に記録します。

---

## 全体サマリー

```
レイヤー            状態           実際にできること
─────────────────────────────────────────────────────────
token/            ✅ 完成         全トークン種別の定義・キーワード判定
lexer/            ✅ 完成         ソースコードを全トークンに変換
ast/              ✅ 完成         全ASTノード型の定義
parser/           ⚠️  部分実装    算術・比較式のみ解析可能
object/           ✅ 完成         全オブジェクト型・環境の実装
evaluator/        ⚠️  部分実装    算術・比較式のみ評価可能
REPL              ❌ 未実装       対話型実行環境なし
```

---

## 詳細: 各パッケージの実装状況

### `token/` — ✅ 完成

**何ができるか**
- 全トークン種別（`LET`, `IDENT`, `INT`, `STRING`, `+`, `==` など）が定義されている
- `LookupIdent` 関数でキーワード（`let`, `fn`, `if` など）か識別子かを判定できる

```go
token.LookupIdent("let")   // → token.LET
token.LookupIdent("myVar") // → token.IDENT
```

**不足しているもの**: なし

---

### `lexer/` — ✅ 完成

**何ができるか**
- ソースコード文字列を受け取り、全トークンを順に生成できる
- 整数・文字列・識別子・演算子・区切り文字・キーワードのすべてを認識する
- テストが書かれており品質が確認されている

```go
l := lexer.New(`let x = "hello";`)
// → LET, IDENT("x"), ASSIGN, STRING("hello"), SEMICOLON, EOF
```

**不足しているもの**: なし

---

### `ast/` — ✅ 完成

**何ができるか**
- `LetStatement`, `ReturnStatement`, `ExpressionStatement`, `BlockStatement`
- `Identifier`, `IntegerLiteral`, `StringLiteral`, `Boolean`
- `PrefixExpression`, `InfixExpression`
- `IfExpression`, `FunctionLiteral`, `CallExpression`

全ASTノード型が定義されており、各ノードの `String()` メソッドでデバッグ出力が可能。

**不足しているもの**: なし（ノード定義は完全）

---

### `parser/` — ⚠️ 部分実装

**何ができるか**

| 構文 | 対応 |
|------|------|
| 整数リテラル (`42`) | ✅ |
| 識別子 (`x`) | ✅ |
| 前置演算子 (`!x`, `-5`) | ✅ |
| 中置演算子 (`1 + 2`, `a == b`) | ✅ |
| 括弧でのグループ化 (`(1 + 2) * 3`) | ✅ |

```go
// 動作する例
p := parser.New(lexer.New("1 + 2 * 3"))
prog := p.ParseProgram() // → InfixExpression(1 + InfixExpression(2 * 3))
```

**まだできないこと**

| 構文 | 状態 | 理由 |
|------|------|------|
| `let x = 5;` | ❌ | `parseStatement` がletを無視する |
| `return x;` | ❌ | `parseStatement` がreturnを無視する |
| `true` / `false` | ❌ | prefixFns に `BOOLEAN` のハンドラなし |
| `"hello"` | ❌ | prefixFns に `STRING` のハンドラなし |
| `if (x > 0) { ... }` | ❌ | prefixFns に `IF` のハンドラなし |
| `fn(x) { x + 1 }` | ❌ | prefixFns に `FUNCTION` のハンドラなし |
| `add(1, 2)` | ❌ | infixFns に `LPAREN` のハンドラなし |

具体的には `parser.go` の `parseStatement()` が現在 `parseExpressionStatement()` しか呼ばず、`let` / `return` を処理していません。また `prefixFns` マップに `token.TRUE`, `token.FALSE`, `token.STRING`, `token.IF`, `token.FUNCTION` が未登録です。

---

### `object/` — ✅ 完成

**何ができるか**
- `Integer`, `Boolean`, `String`, `Null`, `ReturnValue`, `Error`, `Function` の7種のオブジェクト型
- `Environment`（変数スコープ）とネストした `NewEnclosedEnvironment`（クロージャ用）

```go
env := object.NewEnvironment()
env.Set("x", &object.Integer{Value: 42})
val, _ := env.Get("x")
val.Inspect() // → "42"
```

**不足しているもの**: なし（オブジェクト定義は完全）

---

### `evaluator/` — ⚠️ 部分実装

**何ができるか**

| ノード型 | 対応 |
|---------|------|
| `*ast.Program` | ✅ 文のリストを順に評価 |
| `*ast.ExpressionStatement` | ✅ 式文を評価 |
| `*ast.IntegerLiteral` | ✅ 整数値を返す |
| `*ast.PrefixExpression` (`!`, `-`) | ✅ 前置演算を処理 |
| `*ast.InfixExpression` (`+`, `-`, `*`, `/`, `<`, `>`, `==`, `!=`) | ✅ 算術・比較演算 |

```go
// 動作する例
env := object.NewEnvironment()
result := evaluator.Eval(/* 1 + 2 のAST */, env)
result.Inspect() // → "3"
```

**まだできないこと**

| ノード型 | 状態 | 影響 |
|---------|------|------|
| `*ast.LetStatement` | ❌ | 変数束縛ができない |
| `*ast.ReturnStatement` | ❌ | 関数からreturnできない |
| `*ast.Identifier` | ❌ | 変数の参照ができない |
| `*ast.Boolean` | ❌ | true/falseを評価できない |
| `*ast.StringLiteral` | ❌ | 文字列を評価できない |
| `*ast.IfExpression` | ❌ | 条件分岐が使えない |
| `*ast.FunctionLiteral` | ❌ | 関数定義ができない |
| `*ast.CallExpression` | ❌ | 関数呼び出しができない |

なお、整数同士の比較（`5 > 3`）は `Boolean` オブジェクトを返す `nativeBool()` が実装されていますが、`*ast.Boolean`（ソースコードの `true`/`false` リテラル）を評価するケースは未対応です。

---

### `main.go` — ⚠️ デモモード

現在の `main.go` は REPL ではなく、固定式リストを実行するデモです。

```go
// 動作する式（現状）
"5 + 3"           // → "8"
"10 - 2 * 4"      // → "2"
"(5 + 3) * 2"     // → "16"
"-5 + 3"          // → "-2"
"5 == 5"          // → "true"
"5 != 3"          // → "true"
```

```go
// まだ動かない式
"let x = 5"       // parserがletを解析できない
"true"            // parserがbooleanを解析できない
"if (5 > 3) { 1 }" // parserがifを解析できない
```

---

## 次に実装すべきもの（優先順位順）

### 1. Parser の補完

```go
// parseStatement にletとreturnを追加
func (p *Parser) parseStatement() ast.Statement {
    switch p.curToken.Type {
    case token.LET:
        return p.parseLetStatement()
    case token.RETURN:
        return p.parseReturnStatement()
    default:
        return p.parseExpressionStatement()
    }
}
```

```go
// prefixFns にboolean, string, if, fnを追加
p.prefixFns[token.TRUE]     = p.parseBoolean
p.prefixFns[token.FALSE]    = p.parseBoolean
p.prefixFns[token.STRING]   = p.parseStringLiteral
p.prefixFns[token.IF]       = p.parseIfExpression
p.prefixFns[token.FUNCTION] = p.parseFunctionLiteral

// infixFns に関数呼び出しを追加
p.infixFns[token.LPAREN] = p.parseCallExpression
```

### 2. Evaluator の補完

```go
// Eval のswitch にケースを追加
case *ast.LetStatement:
    val := Eval(node.Value, env)
    env.Set(node.Name.Value, val)
    return nil
case *ast.Identifier:
    val, ok := env.Get(node.Value)
    if !ok { return newError("identifier not found: " + node.Value) }
    return val
case *ast.Boolean:
    return nativeBool(node.Value)
// ... if, fn, call, return も同様
```

### 3. REPL の実装

```go
// repl/repl.go
func Start(in io.Reader, out io.Writer) {
    scanner := bufio.NewScanner(in)
    env := object.NewEnvironment()
    for {
        fmt.Fprint(out, ">> ")
        if !scanner.Scan() { return }
        l := lexer.New(scanner.Text())
        p := parser.New(l)
        prog := p.ParseProgram()
        result := evaluator.Eval(prog, env)
        fmt.Fprintln(out, result.Inspect())
    }
}
```

---

## 現時点で動く完全な例

```bash
go run main.go
```

```
5 + 3 = 8
10 - 2 * 4 = 2
(5 + 3) * 2 = 16
-5 + 3 = -2
5 == 5 = true
5 != 3 = true
```

これらは Lexer → Parser → Evaluator のパイプライン全体を通して正しく動いています。
