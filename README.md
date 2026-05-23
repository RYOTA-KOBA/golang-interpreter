# golang-interpreter

Go 言語で一から実装するプログラミング言語インタープリタです。

外部ライブラリを使わず、字句解析・構文解析・評価までを自分の手で組み上げることを目的としています。

## ドキュメント

| ドキュメント | 内容 |
|-------------|------|
| [docs/overview.md](docs/overview.md) | プロジェクト概要・目的・実装状況 |
| [docs/architecture.md](docs/architecture.md) | 各レイヤーの設計と実装詳細 |
| [docs/language-spec.md](docs/language-spec.md) | 実装する言語の文法と意味論 |
| [docs/development.md](docs/development.md) | セットアップ・開発ガイド |

## クイックスタート

```bash
go test ./...   # テストを実行
go build ./...  # ビルド
go vet ./...    # 静的解析
```

## 現在の実装状況

- [x] トークン定義 (`token/`)
- [x] 字句解析器 (`lexer/`)
- [x] 抽象構文木 (`ast/`)
- [ ] 構文解析器 (`parser/`)
- [ ] オブジェクトシステム (`object/`)
- [ ] 評価器 (`evaluator/`)
- [ ] REPL (`repl/`)
