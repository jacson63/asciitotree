// tree2list は dir tree を箇条書き(タブ字下げ)に変換する。
package main

import (
	"asciitotree/src/internal/cli"
	"asciitotree/src/internal/convert"
)

func main() {
	cli.Run("tree2list", convert.TreeToList)
}
