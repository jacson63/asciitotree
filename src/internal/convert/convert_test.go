package convert

import (
	"strings"
	"testing"
)

// 入力と期待値は、1行1項目のバッククォート文字列で書く。
// データはコードの字下げに合わせ、閉じのバッククォートより1段深く書く。
// データ自身の字下げのタブは、そのままタブで書く(doc/overview.md の例と同じ)。

// txt は、先頭の改行と、コードの字下げ(閉じのバッククォートの深さ + 1段)を取り除く。
func txt(s string) string {
	s = strings.TrimPrefix(s, "\n")
	i := strings.LastIndex(s, "\n") + 1
	prefix := s[i:] + "\t"
	lines := strings.SplitAfter(s[:i], "\n")
	for j, l := range lines {
		lines[j] = strings.TrimPrefix(l, prefix)
	}
	return strings.Join(lines, "")
}

// noEOL は、末尾の改行を取り除く。
func noEOL(s string) string { return strings.TrimSuffix(txt(s), "\n") }

// crlf は、改行を CRLF にする。
func crlf(s string) string { return strings.ReplaceAll(txt(s), "\n", "\r\n") }

// nbsp は、`·` を NBSP に置き換える。実際の tree コマンドの字下げを再現するのに使う。
func nbsp(s string) string { return strings.ReplaceAll(txt(s), "·", " ") }

var (
	listRoot = txt(`
		- src
			- main.py
			- util
				- io.py
		- README.md
	`)
	treeRoot = txt(`
		src
		├── main.py
		└── util
		    └── io.py
		README.md
	`)

	listNoRoot = txt(`
			- main.py
			- util
				- io.py
	`)
	treeNoRoot = txt(`
		├── main.py
		└── util
		    └── io.py
	`)
)

func TestListToTree(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		indent int
		want   string
	}{
		{
			name:   "ルートあり・複数ルート",
			in:     listRoot,
			indent: 4,
			want:   treeRoot,
		},
		{
			name:   "ルートなし",
			in:     listNoRoot,
			indent: 4,
			want:   treeNoRoot,
		},
		{
			name: "ルートなしで階層2から始まる(階層を保つ)",
			in: txt(`
						- a
						- b
			`),
			indent: 4,
			want: txt(`
				    ├── a
				    └── b
			`),
		},
		{
			name: "ルートなしで階層2から始まり、子を持つ",
			in: txt(`
						- build/
						- cmd/
							- a
			`),
			indent: 4,
			want: txt(`
				    ├── build/
				    └── cmd/
				        └── a
			`),
		},
		{
			name: "スペース4個+タブ1個は2階層(貼り付けた tree の途中の枝)",
			in: txt(`
				    	- build/
				    	- cmd/
				    		- list2tree
				    		- tree2list
				    	- internal
				    		- cli
			`),
			indent: 4,
			want: txt(`
				    ├── build/
				    ├── cmd/
				    │   ├── list2tree
				    │   └── tree2list
				    └── internal
				        └── cli
			`),
		},
		{
			name: "後から浅い行が出ても、その行の階層を保つ",
			in: txt(`
						- a
					- b
						- c
			`),
			indent: 4,
			want: txt(`
				    └── a
				└── b
				    └── c
			`),
		},
		{
			name: "後から階層0の行が出たらルート",
			in: txt(`
						- a
				- b
					- c
			`),
			indent: 4,
			want: txt(`
				    └── a
				b
				└── c
			`),
		},
		{
			name: "スペース字下げ",
			in: txt(`
				- a
				    - b
				        - c
			`),
			indent: 4,
			want: txt(`
				a
				└── b
				    └── c
			`),
		},
		{
			name: "indent=2",
			in: txt(`
				- a
				  - b
			`),
			indent: 2,
			want: txt(`
				a
				└── b
			`),
		},
		{
			name: "倍数でないスペースは大きい方に寄せる",
			in: txt(`
				- a
				   - b
			`),
			indent: 4,
			want: txt(`
				a
				└── b
			`),
		},
		{
			name: "タブ+スペース1個は2階層",
			in: txt(`
				- a
					- b
					 - c
			`),
			indent: 4,
			want: txt(`
				a
				└── b
				    └── c
			`),
		},
		{
			name: "兄弟の途中に子がある",
			in: txt(`
				- a
					- b
						- c
					- d
			`),
			indent: 4,
			want: txt(`
				a
				├── b
				│   └── c
				└── d
			`),
		},
		{
			name: "階層が飛んだら直前の一段下",
			in: txt(`
				- a
							- b
			`),
			indent: 4,
			want: txt(`
				a
				└── b
			`),
		},
		{
			name: "tree の行が混在",
			in: txt(`
				- a
				├── b
				└── c
			`),
			indent: 4,
			want: txt(`
				a
				├── b
				└── c
			`),
		},
		{
			name: "罫線と - が同じ行は対象外",
			in: txt(`
				- a
				│   - b
			`),
			indent: 4,
			want: txt(`
				a
				│   - b
			`),
		},
		{
			name: "空行はそのまま",
			in: txt(`
				- a

				- b
			`),
			indent: 4,
			want: txt(`
				a

				b
			`),
		},
		{
			name: "末尾の改行なし",
			in: noEOL(`
				- a
					- b
			`),
			indent: 4,
			want: noEOL(`
				a
				└── b
			`),
		},
		{
			name:   "空入力",
			in:     "",
			indent: 4,
			want:   "",
		},
		{
			name: "CRLF は CRLF で返す",
			in: crlf(`
				- a

					- b
			`),
			indent: 4,
			want: crlf(`
				a

				└── b
			`),
		},
		{
			// 末尾の空白が見えなくなるのを避けるため、期待値は通常の文字列で書く
			name:   "名前なしの項目(行末空白なしの -)",
			in:     "- a\n\t-\n",
			indent: 4,
			want:   "a\n└── \n",
		},
		{
			name: "日本語名と全角スペース",
			in: txt(`
				- 日本
					- ａ　ｂ
			`),
			indent: 4,
			want: txt(`
				日本
				└── ａ　ｂ
			`),
		},
		{
			name: "NBSP の字下げ",
			in: nbsp(`
				- a
				····- b
			`),
			indent: 4,
			want: txt(`
				a
				└── b
			`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ListToTree(tt.in, tt.indent); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestTreeToList(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		indent int
		want   string
	}{
		{
			name:   "ルートあり",
			in:     treeRoot,
			indent: 4,
			want:   listRoot,
		},
		{
			name:   "ルートなしは最初の ├── が階層1",
			in:     treeNoRoot,
			indent: 4,
			want:   listNoRoot,
		},
		{
			name: "先頭が字下げされた tree は、その階層を保つ",
			in: txt(`
				    ├── a
				    └── b
			`),
			indent: 4,
			want: txt(`
						- a
						- b
			`),
		},
		{
			name: "箇条書きが混在",
			in: txt(`
				src
					- a
				└── b
			`),
			indent: 4,
			want: txt(`
				- src
					- a
					- b
			`),
		},
		{
			name: "罫線と - が同じ行は対象外",
			in: txt(`
				src
				│   - a
			`),
			indent: 4,
			want: txt(`
				- src
				│   - a
			`),
		},
		{
			name: "スペース字下げの箇条書きが混在(indent=2)",
			in: txt(`
				src
				  - a
				    - b
			`),
			indent: 2,
			want: txt(`
				- src
					- a
						- b
			`),
		},
		{
			name: "タブ+スペース混在の箇条書き",
			in: txt(`
				src
					 - a
			`),
			indent: 4,
			want: txt(`
				- src
						- a
			`),
		},
		{
			name: "末尾の改行なし",
			in: noEOL(`
				src
				└── a
			`),
			indent: 4,
			want: noEOL(`
				- src
					- a
			`),
		},
		{
			name: "CRLF は CRLF で返す",
			in: crlf(`
				src
				└── a
			`),
			indent: 4,
			want: crlf(`
				- src
					- a
			`),
		},
		{
			// `·` は NBSP。実際の tree コマンドは、│ の後ろに NBSP を2個出す
			name: "実際の tree の出力(NBSP の字下げ)",
			in: nbsp(`
				src
				├── a
				│·· ├── b
				│·· └── c
				└── d
			`),
			indent: 4,
			want: txt(`
				- src
					- a
						- b
						- c
					- d
			`),
		},
		{
			name: "罫線行の字下げの端数は切り上げ",
			in: txt(`
				src
				├── a
				│  └── b
			`),
			indent: 4,
			want: txt(`
				- src
					- a
						- b
			`),
		},
		{
			name: "罫線行の字下げのタブは4幅",
			in: txt(`
				a
					└── d
			`),
			indent: 4,
			want: txt(`
				- a
						- d
			`),
		},
		{
			// 末尾の空白が見えなくなるのを避けるため、期待値は通常の文字列で書く
			name:   "名前なしの項目",
			in:     "src\n\t-\n",
			indent: 4,
			want:   "- src\n\t- \n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TreeToList(tt.in, tt.indent); got != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// 往復変換: 変換して戻すと元の構造に戻る。
func TestRoundTrip(t *testing.T) {
	lists := map[string]string{
		"ルートあり": listRoot,
		"ルートなし": listNoRoot,
		"ルートなしで階層2から始まる": txt(`
						- build/
						- cmd/
							- a
						- internal
			`),
		"複数ルート": txt(`
			- a
				- b
			- c
				- d
					- e
			- f
		`),
		"深い階層": txt(`
			- a
				- b
					- c
						- d
							- e
		`),
		"兄弟の途中の子": txt(`
			- a
				- b
					- c
				- d
		`),
	}
	for name, list := range lists {
		t.Run("list→tree→list/"+name, func(t *testing.T) {
			if got := TreeToList(ListToTree(list, 4), 4); got != list {
				t.Errorf("got:\n%q\nwant:\n%q", got, list)
			}
		})
	}

	trees := map[string]string{
		"ルートあり": treeRoot,
		"ルートなし": treeNoRoot,
		"ルートなしで階層2から始まる": txt(`
				    ├── build/
				    ├── cmd/
				    │   └── a
				    └── internal
			`),
		"複数ルート": txt(`
			a
			└── b
			c
			├── d
			│   └── e
			└── f
			h
		`),
		"深い階層": txt(`
			a
			└── b
			    └── c
			        └── d
			            └── e
		`),
		"兄弟の途中の子": txt(`
			a
			├── b
			│   └── c
			└── d
		`),
	}
	for name, tree := range trees {
		t.Run("tree→list→tree/"+name, func(t *testing.T) {
			if got := ListToTree(TreeToList(tree, 4), 4); got != tree {
				t.Errorf("got:\n%q\nwant:\n%q", got, tree)
			}
		})
	}
}

// スペース字下げ(--indent あり・なし)の箇条書きは、タブ字下げと同じ tree になり、戻すとタブ字下げになる。
func TestRoundTripSpaces(t *testing.T) {
	tabs := txt(`
		- a
			- b
				- c
		- d
	`)
	tests := []struct {
		name   string
		list   string
		indent int
	}{
		{
			name: "indent=4(デフォルト)",
			list: txt(`
				- a
				    - b
				        - c
				- d
			`),
			indent: 4,
		},
		{
			name: "indent=2",
			list: txt(`
				- a
				  - b
				    - c
				- d
			`),
			indent: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := ListToTree(tt.list, tt.indent)
			if want := ListToTree(tabs, 4); tree != want {
				t.Errorf("tree:\n%q\nwant:\n%q", tree, want)
			}
			if got := TreeToList(tree, tt.indent); got != tabs {
				t.Errorf("list:\n%q\nwant:\n%q", got, tabs)
			}
		})
	}
}

// 箇条書きと tree が混在した入力は、変換先の形式に統一され、戻しても同じ構造になる。
func TestRoundTripMixed(t *testing.T) {
	mixed := txt(`
		- a
		├── b
		│   └── c
		- d
			- e
	`)
	tree := txt(`
		a
		└── b
		    └── c
		d
		└── e
	`)
	list := txt(`
		- a
			- b
				- c
		- d
			- e
	`)
	if got := ListToTree(mixed, 4); got != tree {
		t.Errorf("list2tree:\n%q\nwant:\n%q", got, tree)
	}
	if got := TreeToList(mixed, 4); got != list {
		t.Errorf("tree2list:\n%q\nwant:\n%q", got, list)
	}
}
