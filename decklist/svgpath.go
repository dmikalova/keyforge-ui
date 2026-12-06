package decklist

import (
	"regexp"
	"strings"
)

// pathData finds the d attribute of an SVG path.
var pathData = regexp.MustCompile(`\sd="([^"]*)"`)

// splitArcs rewrites each path of an SVG so that every arc has its own
// command letter. oksvg draws the second and later arcs of one command with
// the parameters of the first arc, which breaks icons such as the legacy
// mark.
func splitArcs(b []byte) []byte {
	return pathData.ReplaceAllFunc(b, func(m []byte) []byte {
		sub := pathData.FindSubmatch(m)
		d := string(sub[1])

		if !strings.ContainsAny(d, "aA") {
			return m
		}

		return []byte(` d="` + arcPath(d) + `"`)
	})
}

// arcParams is the count of the parameters of one arc.
const arcParams = 7

// arcPath writes path data again with separate numbers, and with the
// command letter before each arc. An arc flag can be one digit with no
// separator, such as "a1 1 0 01.5.5".
func arcPath(d string) string {
	var (
		out strings.Builder
		cmd byte
		arg int
	)

	for i := 0; i < len(d); {
		c := d[i]

		switch {
		case c == ' ' || c == ',' || c == '\t' || c == '\n' || c == '\r':
			i++
		case isCommand(c):
			cmd, arg = c, 0
			out.WriteByte(c)
			i++
		default:
			arc := cmd == 'a' || cmd == 'A'
			if arc && arg > 0 && arg%arcParams == 0 {
				out.WriteByte(' ')
				out.WriteByte(cmd)
			}

			n := numberEnd(d, i)
			if arc && (arg%arcParams == 3 || arg%arcParams == 4) {
				n = i + 1
			}

			out.WriteByte(' ')
			out.WriteString(d[i:n])

			arg++
			i = max(n, i+1)
		}
	}

	return out.String()
}

func isCommand(c byte) bool {
	return strings.IndexByte("MmLlHhVvCcSsQqTtAaZz", c) >= 0
}

// numberEnd returns the end of the number that starts at i: a sign, digits
// with at most one point, and an exponent.
func numberEnd(d string, i int) int {
	if i < len(d) && (d[i] == '-' || d[i] == '+') {
		i++
	}

	point := false

	for i < len(d) {
		c := d[i]

		switch {
		case c >= '0' && c <= '9':
			i++
		case c == '.' && !point:
			point = true
			i++
		case (c == 'e' || c == 'E') && i+1 < len(d):
			i++
			if d[i] == '-' || d[i] == '+' {
				i++
			}
		default:
			return i
		}
	}

	return i
}
