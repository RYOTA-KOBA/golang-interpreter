# 言語仕様

このインタープリタが解釈する言語の構文と意味論を定義します。

---

## データ型

| 型 | リテラル例 | 説明 |
|----|-----------|------|
| 整数 | `0`, `42`, `-10` | 64ビット符号付き整数 |
| 文字列 | `"hello"`, `"foo bar"` | ダブルクォートで囲む |
| 真偽値 | `true`, `false` | |
| 関数 | `fn(x) { x + 1 }` | ファーストクラス関数 |
| null | — | 値のない状態（明示的なリテラルなし） |

---

## 文（Statement）

### 変数束縛 — `let`

```
let <識別子> = <式>;
```

```
let x = 5;
let name = "Alice";
let double = fn(n) { n * 2 };
```

`let` は変数を現在のスコープに束縛します。再代入はサポートしません。

### return 文

```
return <式>;
```

関数の実行を中断し、指定した値を返します。

```
let abs = fn(x) {
  if (x < 0) { return -x; }
  x
};
```

### 式文

式を文として並べることができます。末尾のセミコロンは省略可能です。

```
5 + 3;
add(1, 2)
```

---

## 式（Expression）

### リテラル

```
42          // 整数
"hello"     // 文字列
true        // 真偽値
false
```

### 識別子

```
x
myVariable
```

### 前置演算子

| 演算子 | 意味 | 例 |
|--------|------|----|
| `!` | 論理否定 | `!true` → `false` |
| `-` | 数値の符号反転 | `-5` → `-5` |

### 中置演算子

| 演算子 | 意味 | 優先順位 |
|--------|------|---------|
| `*`, `/` | 乗算・除算 | 高 |
| `+`, `-` | 加算・減算 | 中 |
| `<`, `>` | 比較 | 低 |
| `==`, `!=` | 等値比較 | 最低 |

```
2 + 3 * 4   // → 14  (* が先に評価される)
(2 + 3) * 4 // → 20  (括弧で優先順位を変更)
```

### 条件式 — `if`

```
if (<条件>) { <本体> }
if (<条件>) { <本体> } else { <代替> }
```

`if` は**式**です。値を返します。

```
let result = if (x > 0) { "positive" } else { "non-positive" };
```

条件が `true` でも `false` でもない値（整数など）は `true` として扱います。

### 関数リテラル

```
fn(<引数>, ...) { <本体> }
```

```
let add = fn(x, y) { x + y };
let greet = fn(name) { "Hello, " + name };
```

関数はファーストクラス値です。変数に束縛したり、他の関数の引数として渡したりできます。

関数本体の最後の式の値が関数の戻り値になります（`return` 省略可）。

### 関数呼び出し

```
<関数式>(<引数>, ...)
```

```
add(1, 2)           // → 3
double(add(2, 3))   // → 10  (高階関数)
fn(x) { x * x }(5) // → 25  (即時呼び出し)
```

---

## スコープとクロージャ

関数は定義された時点の環境をキャプチャします（クロージャ）。

```
let makeAdder = fn(x) {
  fn(y) { x + y }
};

let addFive = makeAdder(5);
addFive(3);  // → 8
```

---

## エラー処理

型の不一致や未定義の識別子はランタイムエラーになります。エラーは評価を中断し、エラーメッセージを返します。

```
5 + true    // エラー: type mismatch: INTEGER + BOOLEAN
foobar      // エラー: identifier not found: foobar
```

---

## 文法（EBNF）

```ebnf
program        = statement* EOF

statement      = let-stmt | return-stmt | expression-stmt
let-stmt       = "let" identifier "=" expression ";"
return-stmt    = "return" expression ";"
expression-stmt = expression ";"?

expression     = prefix-expr | infix-expr | grouped-expr
               | if-expr | fn-literal | call-expr
               | identifier | integer | string | boolean

prefix-expr    = ("!" | "-") expression
infix-expr     = expression operator expression
grouped-expr   = "(" expression ")"
if-expr        = "if" "(" expression ")" block-stmt ("else" block-stmt)?
fn-literal     = "fn" "(" params? ")" block-stmt
call-expr      = expression "(" args? ")"
block-stmt     = "{" statement* "}"

params         = identifier ("," identifier)*
args           = expression ("," expression)*

operator       = "+" | "-" | "*" | "/" | "<" | ">" | "==" | "!="
identifier     = letter (letter | digit | "_")*
integer        = digit+
string         = '"' [^"]* '"'
boolean        = "true" | "false"
```
