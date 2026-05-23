# インタプリタとは何か — ゼロから理解するガイド

インタプリタについて全く知らないエンジニアでも読み終えた後に「なぜこのコードがこう動くのか」がわかるように書いています。

---

## プログラミング言語はどうやって動くのか

あなたが `x = 1 + 2` と書いたとき、コンピュータはそれをどう理解するのでしょうか？

コンピュータが直接理解できるのは **機械語（0と1の列）** だけです。`x = 1 + 2` という文字列は、そのままではコンピュータには意味をなしません。そこで必要なのが **翻訳** です。

翻訳の方法は大きく2種類あります。

```
【コンパイル方式】
ソースコード → コンパイラ → 機械語ファイル → 実行
例: C, C++, Go, Rust

【インタプリタ方式】
ソースコード → インタプリタ → その場で実行
例: Python, Ruby, JavaScript（ブラウザ）
```

コンパイル方式は「翻訳してから実行」、インタプリタ方式は「読みながら実行」と覚えると直感的です。

---

## インタプリタとは

**インタプリタ（Interpreter）** は、プログラムのソースコードを一行ずつ（または一文ずつ）読み取り、その場で実行するプログラムです。

日常のアナロジーで言えば、**同時通訳** に近いイメージです。話者の言葉を聞きながら、即座に別の言語で伝える。インタプリタも同様に、ソースコードを読みながら即座に「意味」を解釈して実行します。

### インタプリタとコンパイラの比較

| 特徴 | インタプリタ | コンパイラ |
|------|------------|----------|
| 実行速度 | やや遅い（翻訳しながら動く） | 速い（翻訳済みを動かす） |
| 起動の速さ | 速い（翻訳不要） | 遅い（コンパイル時間が必要） |
| デバッグのしやすさ | しやすい（エラーがすぐ出る） | しにくい（エラーが分かりにくいことも） |
| 可搬性 | 高い（インタプリタがあればどこでも動く） | 低い（OS/アーキテクチャごとにビルドが必要） |
| 代表的な言語 | Python, Ruby, JavaScript | C, C++, Go, Rust |

> **補足**: 現代のJavaScript（V8エンジンなど）はJITコンパイラを内蔵しており、インタプリタとコンパイラの境界は曖昧になっています。

---

## インタプリタの内部構造

「インタプリタ」という一つの箱の中は、実は複数のパーツに分かれています。このプロジェクトで実装しているパイプラインを見てみましょう。

```
ソースコード (文字列)
    "let x = 1 + 2;"
          │
          ▼
    ┌─────────────┐
    │    Lexer    │  字句解析器
    └─────────────┘
          │ Token列
          │ [LET] [IDENT:"x"] [=] [INT:"1"] [+] [INT:"2"] [;]
          ▼
    ┌─────────────┐
    │   Parser    │  構文解析器
    └─────────────┘
          │ 抽象構文木 (AST)
          │      LetStatement
          │      ├─ Name: "x"
          │      └─ Value: InfixExpression(1 + 2)
          ▼
    ┌─────────────┐
    │  Evaluator  │  評価器
    └─────────────┘
          │ 実行結果
          ▼
        x = 3
```

各ステップを順に説明します。

---

## ステップ1: 字句解析（Lexing / Tokenizing）

**Lexer（字句解析器）** は、ソースコードという「文字の羅列」を **トークン（意味のかたまり）** の列に分解します。

```
入力: "let x = 1 + 2;"

出力:
  Token{Type: LET,        Literal: "let"}
  Token{Type: IDENT,      Literal: "x"}
  Token{Type: ASSIGN,     Literal: "="}
  Token{Type: INT,        Literal: "1"}
  Token{Type: PLUS,       Literal: "+"}
  Token{Type: INT,        Literal: "2"}
  Token{Type: SEMICOLON,  Literal: ";"}
  Token{Type: EOF,        Literal: ""}
```

Lexer は「`let` は予約語」「`x` は識別子」「`1` は整数リテラル」「`+` は演算子」という**分類**を行います。文字のスペースや改行はこの段階で無視されます。

人間で例えるなら、英文 `"The cat sat."` を `[The][cat][sat][.]` という単語・記号に分解する作業です。

---

## ステップ2: 構文解析（Parsing）

**Parser（構文解析器）** は、トークン列を受け取り **抽象構文木（AST: Abstract Syntax Tree）** を構築します。

ASTとは、プログラムの構造を木（ツリー）の形で表したものです。

```
let x = 1 + 2;

            LetStatement
            ├─ Name: Identifier("x")
            └─ Value: InfixExpression
                      ├─ Left:  IntegerLiteral(1)
                      ├─ Op:    "+"
                      └─ Right: IntegerLiteral(2)
```

ツリー構造にする理由は、**演算子の優先順位**を自然に表現できるからです。

```
1 + 2 * 3  →  1 + (2 * 3)  ※ * は + より優先度が高い

            InfixExpression
            ├─ Left:  IntegerLiteral(1)
            ├─ Op:    "+"
            └─ Right: InfixExpression
                      ├─ Left:  IntegerLiteral(2)
                      ├─ Op:    "*"
                      └─ Right: IntegerLiteral(3)
```

ツリーの葉（末端）から先に評価すると、`2 * 3 = 6` が先に計算され、次に `1 + 6 = 7` が得られます。

このプロジェクトでは **Pratt パーサー（トップダウン演算子優先順位法）** を使っています。これは各トークン種別に「自分がどのように解析されるか」の関数を紐づけるシンプルで拡張性の高い手法です。

---

## ステップ3: 評価（Evaluation）

**Evaluator（評価器）** は、ASTを再帰的に走査（ツリーウォーク）して実際の値を計算します。

```go
// 疑似コード
func Eval(node) {
    switch node.type {
    case InfixExpression:
        left  := Eval(node.Left)   // 再帰的に左辺を評価
        right := Eval(node.Right)  // 再帰的に右辺を評価
        return compute(node.Op, left, right)
    case IntegerLiteral:
        return node.Value  // そのまま返す
    }
}
```

`1 + 2 * 3` のASTを評価すると：

1. `Eval(InfixExpression(1 + ...))` を呼ぶ
2. 左辺: `Eval(IntegerLiteral(1))` → `1`
3. 右辺: `Eval(InfixExpression(2 * 3))` → 再帰
   - `Eval(IntegerLiteral(2))` → `2`
   - `Eval(IntegerLiteral(3))` → `3`
   - `2 * 3` → `6`
4. `1 + 6` → `7`

---

## オブジェクトシステムとは

評価器が計算した値は **オブジェクト（Object）** として表現されます。

```go
type Object interface {
    Type()    ObjectType  // "INTEGER", "STRING", "BOOLEAN" など
    Inspect() string      // 値を文字列で表示
}
```

このインターフェースを満たす型が `Integer`, `Boolean`, `String`, `Function`, `Error` などです。

```
評価結果の例:
  1 + 2        → Integer{Value: 3}
  "hello"      → String{Value: "hello"}
  true         → Boolean{Value: true}
  5 + true     → Error{Message: "type mismatch: INTEGER + BOOLEAN"}
```

---

## 変数とスコープ

変数束縛（`let x = 5`）を実現するために **環境（Environment）** という辞書を持ちます。

```
Environment {
    "x" → Integer(5),
    "y" → Integer(10),
    outer → nil  （外側のスコープ）
}
```

関数の呼び出し時には「内側の環境」を作り、外側の環境へのポインタを持たせます。これが **クロージャ** の仕組みです。

```
let makeAdder = fn(x) {
    fn(y) { x + y }  ← この時点で x=5 を「覚えている」
};

let add5 = makeAdder(5);
add5(3)  → 8
```

---

## REPL とは

**REPL（Read-Eval-Print Loop）** は、対話型の実行環境です。

```
Read   → ユーザーの入力を1行読む
Eval   → インタプリタで評価する
Print  → 結果を表示する
Loop   → 繰り返す
```

Python の対話モード（`python3` コマンドで起動する画面）がまさにREPLです。

```
>> let x = 5
>> x + 3
8
>> fn(a) { a * a }(4)
16
```

---

## まとめ: インタプリタの全体像

```
ソースコード（文字列）
    ↓ Lexer（字句解析器）
トークン列
    ↓ Parser（構文解析器）
抽象構文木（AST）
    ↓ Evaluator（評価器） ← Environmentで変数を管理
実行結果（Object）
    ↓ REPL
ユーザーへの出力
```

各レイヤーが独立しているため、「Lexerのバグ」と「Parserのバグ」は別々にテストでき、デバッグが容易です。また、将来的にEvaluatorをバイトコードコンパイラに置き換えることも可能です。

---

## 参考文献

- Thorsten Ball 著 *Writing An Interpreter In Go* — このプロジェクトのベース
- Robert Nystrom 著 *Crafting Interpreters* — 無料でWeb公開されている入門書（英語）
