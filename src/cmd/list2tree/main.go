// list2tree は箇条書き(字下げ)を dir tree に変換する。
package main

import (
	"asciitotree/src/internal/cli"
	"asciitotree/src/internal/convert"
)

func main() {
	cli.Run("list2tree", convert.ListToTree)
}
