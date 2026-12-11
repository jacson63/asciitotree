// Package convert は箇条書き(字下げ)と dir tree を相互変換する。
package convert

import "strings"

// entry は入力の1行。node が false の行は変換せずそのまま出力する。
type entry struct {
	node  bool
	level int
	name  string
	raw   string
}

// parse は各行の形式を行ごとに判定する。indent はスペース何個で1階層とするか。
func parse(lines []string, indent int) []entry {
	entries := make([]entry, len(lines))
	for i, line := range lines {
		entries[i] = parseLine(line, indent)
	}
	return entries
}

func parseLine(line string, indent int) entry {
	raw := entry{raw: line}
	if strings.TrimSpace(line) == "" {
		return raw
	}

	// tree コマンドは字下げに NBSP を使うので、空白として扱う
	rest := strings.TrimLeft(line, " \t│ ")
	prefix := line[:len(line)-len(rest)]
	isItem := rest == "-" || strings.HasPrefix(rest, "- ") // 行末空白が削られた "-" も項目

	switch {
	case strings.HasPrefix(rest, "├── "), strings.HasPrefix(rest, "└── "):
		units := indentLevel(prefix, treeUnit, treeUnit)
		return entry{node: true, level: units + 1, name: trimName(rest[len("├── "):])}
	case isItem:
		if strings.Contains(prefix, "│") {
			return raw // 罫線と箇条書きが同じ行にある行は対象外
		}
		name := ""
		if rest != "-" {
			name = trimName(rest[2:])
		}
		return entry{node: true, level: indentLevel(prefix, indent, indent), name: name}
	case prefix == "":
		return entry{node: true, level: 0, name: trimName(rest)}
	}
	return raw
}

// treeUnit は tree の1階層の幅。
const treeUnit = 4

// indentLevel は字下げの幅(タブは tabWidth 個分)を、unit の倍数に切り上げて階層にする。
func indentLevel(prefix string, tabWidth, unit int) int {
	width := 0
	for _, r := range prefix {
		if r == '\t' {
			width += tabWidth
		} else {
			width++
		}
	}
	return (width + unit - 1) / unit
}

func trimName(s string) string {
	return strings.TrimRight(s, " \t\r")
}

// ListToTree は箇条書きを dir tree に変換する。
func ListToTree(input string, indent int) string {
	return convert(input, indent, renderTree)
}

// TreeToList は dir tree を箇条書きに変換する。
func TreeToList(input string, indent int) string {
	return convert(input, indent, renderList)
}

func convert(input string, indent int, render func([]entry) []string) string {
	// CRLF の入力は、LF として処理して CRLF で返す
	crlf := strings.Contains(input, "\r\n")
	if crlf {
		input = strings.ReplaceAll(input, "\r\n", "\n")
	}
	trailing := strings.HasSuffix(input, "\n")
	input = strings.TrimSuffix(input, "\n")
	if input == "" {
		return input
	}
	out := strings.Join(render(parse(strings.Split(input, "\n"), indent)), "\n")
	if trailing {
		out += "\n"
	}
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return out
}

func renderList(entries []entry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		if e.node {
			out[i] = strings.Repeat("\t", e.level) + "- " + e.name
		} else {
			out[i] = e.raw
		}
	}
	return out
}

func renderTree(entries []entry) []string {
	levels := treeLevels(entries)
	maxLevel := 0
	for _, l := range levels {
		maxLevel = max(maxLevel, l)
	}
	last := make([]bool, maxLevel+1)    // last[d] は、階層 d の直近の行が兄弟の最後か
	present := make([]bool, maxLevel+1) // present[d] は、階層 d の祖先の行が(入力に)あるか
	out := make([]string, len(entries))
	for i, e := range entries {
		if !e.node {
			out[i] = e.raw
			continue
		}
		level := levels[i]
		clear(present[level:]) // この行より深い階層の祖先は、もう当てはまらない
		if level == 0 {
			out[i] = e.name
			continue
		}
		last[level] = isLastSibling(entries, levels, i)
		present[level] = true
		var b strings.Builder
		for d := 1; d < level; d++ {
			if !present[d] || last[d] { // 祖先が入力にない階層は、縦線を引かない
				b.WriteString("    ")
			} else {
				b.WriteString("│   ")
			}
		}
		if last[level] {
			b.WriteString("└── ")
		} else {
			b.WriteString("├── ")
		}
		b.WriteString(e.name)
		out[i] = b.String()
	}
	return out
}

// treeLevels は tree 出力用の階層を返す。
//   - 先頭の行の階層は、そのまま保つ(ルートを勝手に足さない)
//   - 2行目以降は、階層が飛んだ場合に、直前の行の一段下にする
func treeLevels(entries []entry) []int {
	levels := make([]int, len(entries))
	prev := 0
	started := false
	for i, e := range entries {
		if !e.node {
			continue
		}
		level := e.level
		if started {
			level = min(level, prev+1)
		}
		levels[i] = level
		prev = level
		started = true
	}
	return levels
}

// isLastSibling は、i 行目の後に同じ階層の行が続かないかを返す。
func isLastSibling(entries []entry, levels []int, i int) bool {
	for j := i + 1; j < len(entries); j++ {
		if !entries[j].node {
			continue
		}
		if levels[j] < levels[i] {
			return true
		}
		if levels[j] == levels[i] {
			return false
		}
	}
	return true
}
