package cli

import (
	"bytes"
	"strings"
	"testing"
)

// 受け取った indent を出力に書く変換関数。
func echoIndent(input string, indent int) string {
	return strings.TrimSpace(input) + ":" + string(rune('0'+indent))
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
	}{
		{"indent のデフォルトは4", nil, 0, "x:4"},
		{"--indent を渡せる", []string{"--indent", "2"}, 0, "x:2"},
		{"--indent=3 の形式", []string{"--indent=3"}, 0, "x:3"},
		{"--indent 0 は拒否", []string{"--indent", "0"}, 2, ""},
		{"--indent に負の値は拒否", []string{"--indent=-1"}, 2, ""},
		{"--indent に数字以外は拒否", []string{"--indent", "a"}, 2, ""},
		{"未知のオプションは拒否", []string{"--foo"}, 2, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run("cmd", tt.args, strings.NewReader("x\n"), &out, &errOut, echoIndent)
			if code != tt.wantCode {
				t.Errorf("終了コード: got %d, want %d", code, tt.wantCode)
			}
			if out.String() != tt.wantOut {
				t.Errorf("出力: got %q, want %q", out.String(), tt.wantOut)
			}
			if tt.wantCode != 0 && errOut.Len() == 0 {
				t.Error("エラーメッセージが出ていない")
			}
		})
	}
}
