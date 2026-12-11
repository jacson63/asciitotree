// Package cli は2つのコマンドが共有する入出力の処理を持つ。
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// Run は標準入力を読み、conv で変換した結果を標準出力に書く。
func Run(name string, conv func(input string, indent int) string) {
	os.Exit(run(name, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, conv))
}

// run は終了コードを返す。0: 成功、1: 読み込み失敗、2: 引数が不正。
func run(name string, args []string, in io.Reader, out, errOut io.Writer, conv func(string, int) string) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(errOut)
	indent := fs.Int("indent", 4, "スペース何個を1階層として読むか")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *indent < 1 {
		fmt.Fprintln(errOut, name+": --indent は1以上を指定してください")
		return 2
	}

	input, err := io.ReadAll(in)
	if err != nil {
		fmt.Fprintln(errOut, name+":", err)
		return 1
	}
	fmt.Fprint(out, conv(string(input), *indent))
	return 0
}
