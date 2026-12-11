# General Principles
@CLAUDE_GUIDE.md

# プロジェクト

- md の「箇条書き + タブ字下げ」と dir tree を相互変換する CLI(Go)
- vim / nvim の visual モードで選択した範囲を、標準入出力で変換する
- コマンドは2つ: `list2tree`(箇条書き → tree)、`tree2list`(tree → 箇条書き)

## ソース構成

```
.
├── go.mod                  モジュール名 asciitotree
├── bin/                    ビルド生成物(自動生成)
└── src/                    ソース
    ├── build/              ソースビルド用バッチ
    ├── cmd/
    │   ├── list2tree       list2tree の入口
    │   └── tree2list       tree2list の入口
    └── internal
        ├── cli             2コマンド共通の入出力と --indent(run はテスト可能)
        └── convert         変換ロジック(convert.go)とテスト(convert_test.go)
```

- テストは `go test ./...`(品質ゲートは doc/requirements.md)
- テストデータは、閉じのバッククォートより1段深く書く(`convert_test.go` 冒頭を参照)

## 資料

- [README.md](README.md): CLI と vim のつなぎ方
- [doc/overview.md](doc/overview.md): 仕様・要件
- [doc/requirements.md](doc/requirements.md): 品質ゲート
