// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package citeclass

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	minPiece = 6

	minValueTokens = 4

	minWord = 4

	maxRecordLines = 64
)

type logLine struct {
	raw    string
	fields map[string]string
	msg    string
}

type prefixFormat struct {
	re    *regexp.Regexp
	names []string
}

var prefixFormats = []prefixFormat{
	{regexp.MustCompile(`^((?:\d{4}-)?\d\d-\d\d) (\d\d:\d\d:\d\d\.\d+) (\d+) (\d+) ([VDIWEFAS]) ([^:]*?) ?: ?(.*)$`),
		[]string{"date", "time", "pid", "tid", "level", "tag"}},
	{regexp.MustCompile(`^((?:\d{4}-)?\d\d-\d\d) (\d\d:\d\d:\d\d\.\d+) ([VDIWEFAS])/([^(]*?) ?\( ?(\d+)\): ?(.*)$`),
		[]string{"date", "time", "level", "tag", "pid"}},
	{regexp.MustCompile(`^([VDIWEFAS])/([^(]*?) ?\( ?(\d+)\): ?(.*)$`), []string{"level", "tag", "pid"}},
	{regexp.MustCompile(`^(?:<(\d+)>)?\[ ?(\d+\.\d+)\] ?(.*)$`), []string{"prio", "ktime"}},
	{regexp.MustCompile(`^([A-Z][a-z]{2} \d{1,2} \d\d:\d\d:\d\d) (?:(\S+) )?([^\s\[\]:]+)(?:\[(\d+)\])?: ?(.*)$`),
		[]string{"stamp", "host", "proc", "pid"}},
}

var timeFields = map[string]bool{"date": true, "time": true, "ktime": true, "stamp": true}

func normalSpacing(s string) string { return strings.ReplaceAll(collapse(s), " :", ":") }

func parseLine(s string) logLine {
	l := logLine{raw: s}
	if s == "" {
		return l
	}
	var try []int
	switch r := s[0]; {
	case r >= '0' && r <= '9':
		try = []int{0, 1}
	case r == '<' || r == '[':
		try = []int{3}
	case r >= 'A' && r <= 'Z':
		try = []int{2, 4}
	default:
		return l
	}
	for _, i := range try {
		f := prefixFormats[i]
		m := f.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		l.fields = map[string]string{}
		for j, name := range f.names {
			if v := strings.TrimSpace(m[j+1]); v != "" {
				if name == "pid" || name == "tid" {
					v = strings.TrimLeft(v, "0")
				}
				l.fields[name] = v
			}
		}
		l.msg = m[len(m)-1]
		return l
	}
	return l
}

type piece struct {
	logLine
	tokens []string
}

type match int

const (
	matchNone match = iota
	matchFound
	matchOneValue
)

func (p piece) against(l logLine, lineTokens []string) match {
	if strings.Contains(l.raw, p.raw) {
		return matchFound
	}
	if p.fields != nil && l.fields != nil && utf8.RuneCountInString(p.msg) >= minPiece && strings.Contains(l.msg, p.msg) {
		shared, differ := 0, 0
		for k, v := range p.fields {
			if lv, ok := l.fields[k]; ok {
				shared++
				if lv != v {
					differ++
				}
			}
		}
		switch {
		case shared > 0 && differ == 0:
			return matchFound
		case shared > 0 && differ == 1:
			return matchOneValue
		}
	}
	if oneValueOff(p.tokens, lineTokens) {
		return matchOneValue
	}
	return matchNone
}

func oneValueOff(p, line []string) bool {
	n := len(p)
	if n < minValueTokens {
		return false
	}
	for i := 0; i+n <= len(line); i++ {
		diff := -1
		for j := 0; j < n; j++ {
			a, b := p[j], line[i+j]
			if a == b || j == 0 && strings.HasSuffix(b, a) || j == n-1 && strings.HasPrefix(b, a) {
				continue
			}
			if diff >= 0 || !values(a, b) {
				diff = -2
				break
			}
			diff = j
		}
		if diff >= 0 {
			return true
		}
	}
	return false
}

var valueCore = regexp.MustCompile(`^[-+]?[0-9a-fA-F]*[0-9][0-9a-fA-F]*(?:[.:][0-9a-fA-F]+)*$`)

func values(a, b string) bool {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	j := 0
	for j < len(a)-i && j < len(b)-i && a[len(a)-1-j] == b[len(b)-1-j] {
		j++
	}

	for i > 0 && isHexDigit(a[i-1]) {
		i--
	}
	for j > 0 && isHexDigit(a[len(a)-j]) {
		j--
	}
	ca, cb := a[i:len(a)-j], b[i:len(b)-j]
	return ca != "" && cb != "" && valueCore.MatchString(ca) && valueCore.MatchString(cb)
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

var splitter = regexp.MustCompile(`\[\s*(?:\.\.\.+|…)\s*\]|\.\.\.+|…|\r?\n| / `)

func reshapedPieces(quote string) []piece {
	var out []piece
	for _, t := range quoteParts(quote, normalSpacing) {
		out = append(out, piece{logLine: parseLine(t), tokens: strings.Fields(t)})
	}
	return out
}

func quoteParts(quote string, norm func(string) string) []string {
	var out []string
	for _, part := range splitter.Split(quote, -1) {
		if t := norm(part); utf8.RuneCountInString(t) >= minPiece {
			out = append(out, t)
		}
	}
	return out
}

func LineParts(quote string) []string { return quoteParts(quote, collapse) }

func wordsOf(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if utf8.RuneCountInString(w) >= minWord {
			out = append(out, w)
		}
	}
	return out
}

type slot struct {
	first, last int
	line        logLine
	tokens      []string
}

func recordKey(l logLine) string {
	if l.fields == nil || l.fields["pid"] == "" && l.fields["tag"] == "" && l.fields["proc"] == "" {
		return ""
	}
	var b strings.Builder
	for _, n := range slices.Sorted(maps.Keys(l.fields)) {
		if !timeFields[n] {
			b.WriteString("\x00" + n + "=" + l.fields[n])
		}
	}
	return b.String()
}

type rejoiner struct {
	key   string
	first int
	head  logLine
	msgs  []string
}

func (r *rejoiner) add(n int, l logLine) []slot {
	k := recordKey(l)
	if k == "" || k != r.key || len(r.msgs) >= maxRecordLines {
		r.key, r.first, r.head, r.msgs = k, n, l, []string{l.msg}
		return nil
	}
	r.msgs = append(r.msgs, l.msg)
	var out []slot
	for _, sep := range []string{" ", ""} {
		msg := strings.Join(r.msgs, sep)
		prefix := strings.TrimSuffix(r.head.raw, r.head.msg)
		rl := logLine{raw: prefix + msg, fields: r.head.fields, msg: msg}
		out = append(out, slot{first: r.first, last: n, line: rl, tokens: strings.Fields(rl.raw)})
	}
	return out
}

func slotsOf(text []string, lo int) []slot {
	var out []slot
	var r rejoiner
	for i, t := range text {
		n := lo + i
		l := parseLine(normalSpacing(t))
		out = append(out, slot{first: n, last: n, line: l, tokens: strings.Fields(l.raw)})
		out = append(out, r.add(n, l)...)
	}
	return out
}

func inOrder(pieces []piece, slots []slot) bool {
	atLine, atOff := -1, 0
	for _, p := range pieces {
		ok := false
		for _, s := range slots {
			if s.first < atLine || s.first == atLine && s.last != s.first {
				continue
			}
			if s.first == atLine {
				if i := strings.Index(s.line.raw[min(atOff, len(s.line.raw)):], p.raw); i >= 0 {
					atOff, ok = atOff+i+len(p.raw), true
					break
				}
				continue
			}
			if p.against(s.line, nil) != matchFound {
				continue
			}
			atLine, atOff, ok = s.last, len(s.line.raw), true
			if i := strings.Index(s.line.raw, p.raw); i >= 0 && s.first == s.last {
				atOff = i + len(p.raw)
			}
			break
		}
		if !ok {
			return false
		}
	}
	return true
}

type ladder struct {
	found, oneValue []bool
	words           map[string]bool
}

func newLadder(pieces []piece, words []string) *ladder {
	l := &ladder{found: make([]bool, len(pieces)), oneValue: make([]bool, len(pieces)), words: map[string]bool{}}
	for _, w := range words {
		l.words[w] = false
	}
	return l
}

func (l *ladder) see(pieces []piece, s slot) {
	for i, p := range pieces {
		if l.found[i] {
			continue
		}
		switch p.against(s.line, s.tokens) {
		case matchFound:
			l.found[i] = true
		case matchOneValue:
			l.oneValue[i] = true
		}
	}
	if s.first == s.last {
		l.seeWords(s.line.raw)
	}
}

func (l *ladder) seeWords(text string) {
	for _, w := range wordsOf(text) {
		if seen, ok := l.words[w]; ok && !seen {
			l.words[w] = true
		}
	}
}

func (l *ladder) reshapedAll() bool { return len(l.found) > 0 && !slices.Contains(l.found, false) }

func (l *ladder) oneValueOff() bool {
	missing := -1
	for i, f := range l.found {
		if f {
			continue
		}
		if missing >= 0 {
			return false
		}
		missing = i
	}
	return missing >= 0 && l.oneValue[missing]
}

func (l *ladder) paraphrased() bool {
	if len(l.words) == 0 {
		return false
	}
	for _, seen := range l.words {
		if !seen {
			return false
		}
	}
	return true
}
