# asciitotree

- 箇条書き(タブ字下げ)と dir tree を相互変換する CLI
- 仕様は [doc/overview.md](doc/overview.md) を参照

## コマンド

| コマンド | 変換 |
|----------|------|
| `list2tree` | 箇条書き → dir tree |
| `tree2list` | dir tree → 箇条書き |

- 入力は標準入力、出力は標準出力
- オプション: `--indent N` (スペース N 個で1階層。デフォルト 4)
- インストール: `go install ./src/cmd/...`(`GOPATH/bin` を PATH に通しておく)

## vim / nvim から呼ぶ

- 選択範囲を標準入出力に通して、結果で置き換える
- 基本形(手で打つ場合)

```vim
:'<,'>!list2tree
```

- function から呼ぶ例

```vim
function! List2Tree() range
  execute a:firstline . ',' . a:lastline . '!list2tree'
endfunction

function! Tree2List() range
  execute a:firstline . ',' . a:lastline . '!tree2list'
endfunction
```

- visual モードで使う(`:call` は選択範囲を自動で引き継ぐ)

```vim
xnoremap <silent> <leader>lt :call List2Tree()<CR>
xnoremap <silent> <leader>tl :call Tree2List()<CR>
```

- `--indent` を変えたい場合は、`!list2tree --indent 2` のようにコマンドへ追記する

## VSCodeVim から呼ぶ

- VSCodeVim は `settings.json` にキーを割り当てる
- 先に `src\build\build.bat` で `bin\` に exe を作る(PATH を通さず、フルパスで指定する)
- `settings.json`(`\` は `\\` と書く。パスは自分の環境に合わせる)

```json
"vim.leader": "<space>",
"vim.visualModeKeyBindingsNonRecursive": [
  {
    "before": ["<leader>", "l", "t"],
    "commands": [
      ":'<,'>!C:\\path\\to\\asciitotree\\bin\\list2tree.exe",
      "extension.vim_escape"
    ]
  },
  {
    "before": ["<leader>", "t", "l"],
    "commands": [
      ":'<,'>!C:\\path\\to\\asciitotree\\bin\\tree2list.exe",
      "extension.vim_escape"
    ]
  }
]
```

- 使い方: `V` で行を選び、スペース `l` `t`(箇条書き → tree)/ スペース `t` `l`(tree → 箇条書き)
- 末尾の `extension.vim_escape` は、実行後にビジュアルモードを抜けて変換を確定させる
- `.vimrc` に同じキーのマッピングがある場合は、どちらかを外す
