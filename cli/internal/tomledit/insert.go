// Package tomledit adds settings without re-encoding a TOML document.
package tomledit

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2/unstable"
)

// InsertTables adds children to the top-level table. Each entry in
// children has a name and a map of already encoded TOML values.
// The caller validates the input TOML and checks for existing names.
func InsertTables(src []byte, table string, children map[string]map[string]string) ([]byte, error) {
	if len(children) == 0 {
		return src, nil
	}
	eol := "\n"
	if bytes.Contains(src, []byte("\r\n")) {
		eol = "\r\n"
	}
	var parser unstable.Parser
	parser.Reset(src)
	atRoot := true
	for parser.NextExpression() {
		expr := parser.Expression()
		if expr.Kind == unstable.Table || expr.Kind == unstable.ArrayTable {
			atRoot = false
		}
		if atRoot && expr.Kind == unstable.KeyValue && isKey(expr, table) && expr.Value().Kind == unstable.InlineTable {
			var fields []string
			for _, name := range slices.Sorted(maps.Keys(children)) {
				fields = append(fields, strconv.Quote(name)+" = "+inline(children[name]))
			}
			value := expr.Value()
			addition := " " + strings.Join(fields, ", ")
			if value.Child() != nil {
				addition += ","
			} else {
				addition += " "
			}
			return splice(src, int(value.Raw.Offset)+1, addition), nil
		}
	}
	if err := parser.Error(); err != nil {
		return nil, err
	}
	var insert strings.Builder
	if len(src) > 0 {
		if src[len(src)-1] != '\n' {
			insert.WriteString(eol)
		}
		insert.WriteString(eol)
	}
	for i, name := range slices.Sorted(maps.Keys(children)) {
		if i > 0 {
			insert.WriteString(eol)
		}
		fmt.Fprintf(&insert, "[%s.%s]%s", table, strconv.Quote(name), eol)
		for _, field := range slices.Sorted(maps.Keys(children[name])) {
			fmt.Fprintf(&insert, "%s = %s%s", field, children[name][field], eol)
		}
	}
	return splice(src, len(src), insert.String()), nil
}

func isKey(node *unstable.Node, name string) bool {
	keys := node.Key()
	return keys.Next() && string(keys.Node().Data) == name && keys.IsLast()
}

func inline(fields map[string]string) string {
	pairs := make([]string, 0, len(fields))
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		pairs = append(pairs, field+" = "+fields[field])
	}
	return "{ " + strings.Join(pairs, ", ") + " }"
}

func splice(src []byte, at int, insertion string) []byte {
	out := make([]byte, 0, len(src)+len(insertion))
	out = append(out, src[:at]...)
	out = append(out, insertion...)
	return append(out, src[at:]...)
}
