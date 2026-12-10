// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func equivalent(kind FactKind, accepted []factValue, tol tolerance, s string, read readResult, matchAt func(int, factValue) bool) bool {
	if kind == FactKindIdentifier {
		return identifierEquivalent(accepted, tol, s)
	}
	for _, f := range formsOf(kind, s) {
		if matchesAny(accepted, matchAt, f.v) {
			return true
		}
	}

	if read == readOne {
		return false
	}
	a, b, ok := rangeEnds(kind, s)
	if !ok {
		return false
	}
	for i := range accepted {
		if matchAt(i, a) && matchAt(i, b) && forward(accepted[i], a, b) {
			return true
		}
	}
	return false
}

type valueForm struct {
	v     factValue
	label string
}

func formsOf(kind FactKind, s string) []valueForm {
	var out []valueForm
	add := func(v factValue, label string) { out = append(out, valueForm{v, label}) }
	switch kind {
	case FactKindCount:
		if n, ok := numberWords(s); ok {
			add(factValue{num: float64(n), res: 1}, "in number words")
		}
	case FactKindTime:
		if v, ok := logTimestamp(s); ok {
			add(v, "")
		}
		if v, ok := dateTimeAsClock(s); ok {
			add(v, "after its date")
		}
		if v, ok := compoundDuration(s); ok {
			add(v, "in several units")
		}
	case FactKindValue:
		if v, ok := compoundDuration(s); ok {
			add(factValue{num: v.num, res: v.res, unit: "s"}, "in several units")
		}
	}
	return out
}

func matchesAny(accepted []factValue, matchAt func(int, factValue) bool, v factValue) bool {
	for i := range accepted {
		if matchAt(i, v) {
			return true
		}
	}
	return false
}

func forward(key, a, b factValue) bool {
	if key.form != timeClock || a.form != timeClock {
		return true
	}
	offset := func(v factValue) float64 {
		return math.Mod(v.num-key.num+1.5*secondsPerDay, secondsPerDay) - secondsPerDay/2
	}
	return offset(a) <= offset(b)
}

const dashes = "-‐‑‒–—"

func numberWords(s string) (int, bool) {
	words := strings.Fields(strings.ToLower(strings.Map(func(r rune) rune {
		if strings.ContainsRune(dashes, r) {
			return ' '
		}
		return r
	}, s)))
	if len(words) == 1 && (words[0] == "none" || words[0] == "no" || words[0] == "zero") {
		return 0, true
	}
	total, group := 0, 0

	last := ""
	for i, w := range words {
		n, small := smallNumbers[w]
		tens, isTens := tensNumbers[w]
		switch {
		case w == "and" && (last == "hundred" || last == "thousand") && i < len(words)-1:
		case small && (last == "" || last == "hundred" || last == "thousand" || last == "and" || last == "tens" && n < 10):
			group += n
			w = "unit"
		case isTens && (last == "" || last == "hundred" || last == "thousand" || last == "and"):
			group += tens
			w = "tens"
		case w == "hundred" && last == "unit" && group < 10:
			group *= 100
		case w == "thousand" && (last == "unit" || last == "tens" || last == "hundred") && total == 0 && group < 1000:
			total, group = group*1000, 0
		default:
			return 0, false
		}
		last = w
	}
	return total + group, last != "" && last != "and"
}

var smallNumbers = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16, "seventeen": 17,
	"eighteen": 18, "nineteen": 19,
}

var tensNumbers = map[string]int{
	"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
}

const monthWord = `(?:jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)(?:\.|\b)`

var leadingDate = regexp.MustCompile(`(?i)^\s*(?:\d{4}[-/.](?P<ymonth>\d{1,2})[-/.](?P<yday>\d{1,2})|` +
	`(?P<dday>\d{1,2})[-/.](?P<dmonth>\d{1,2})[-/.]\d{4}|` + monthWord + `\s+\d{1,2}(?:,?\s+\d{4})?|\d{1,2}\s+` + monthWord +
	`(?:\s+\d{4})?|(?P<month>\d{1,2})[-/](?P<day>\d{1,2}))(?:T|,?\s+)(?P<time>\d{1,2}:\d{2})`)

var (
	leadingDateMonthDay = [][2]int{
		{leadingDate.SubexpIndex("ymonth"), leadingDate.SubexpIndex("yday")},
		{leadingDate.SubexpIndex("dmonth"), leadingDate.SubexpIndex("dday")},
		{leadingDate.SubexpIndex("month"), leadingDate.SubexpIndex("day")},
	}
	leadingDateTime = leadingDate.SubexpIndex("time")
)

func dateTimeAsClock(s string) (factValue, bool) {
	m := leadingDate.FindStringSubmatchIndex(s)
	if m == nil {
		return factValue{}, false
	}
	group := func(i int) (int, bool) {
		if m[2*i] < 0 {
			return 0, false
		}
		n, err := strconv.Atoi(s[m[2*i]:m[2*i+1]])
		return n, err == nil
	}
	for _, md := range leadingDateMonthDay {
		month, dated := group(md[0])
		day, _ := group(md[1])
		if dated && (month < 1 || month > 12 || day < 1 || day > 31) {
			return factValue{}, false
		}
	}
	v, read := readTime(s[m[2*leadingDateTime]:])
	return v, read == readOne && v.form == timeClock
}

var zonedLogTimestamp = regexp.MustCompile(`^(\d{4})([-/.])(\d{1,2})([-/.])(\d{1,2})(?:T|,?\s+)(\d{1,2}):(\d{2}):(\d{2})(?:[.,](\d{1,9}))?\s*(Z|UTC|GMT|([+-])(\d{2}):?(\d{2}))$`)

func logTimestamp(s string) (factValue, bool) {
	m := zonedLogTimestamp.FindStringSubmatch(s)
	if m == nil || m[2] != m[4] {
		return factValue{}, false
	}
	num := func(i int) int { n, _ := strconv.Atoi(m[i]); return n }
	zone := "Z"
	if m[11] != "" {
		zone = m[11] + m[12] + ":" + m[13]
	}
	frac := ""
	if m[9] != "" {
		frac = "." + m[9]
	}
	ts := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d%s%s", num(1), num(3), num(5), num(6), num(7), num(8), frac, zone)
	at, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return factValue{}, false
	}
	return factValue{at: at, form: timeTimestamp, res: timestampRes(ts)}, true
}

var durationPart = regexp.MustCompile(`^\s*,?\s*(\d+(?:\.\d+)?)\s*([A-Za-zµμ]+)`)

func compoundDuration(s string) (factValue, bool) {
	rest := strings.TrimPrefix(strings.TrimSpace(s), "+")
	var sum, last, res float64
	fraction := false
	parts := 0
	for rest != "" {
		m := durationPart.FindStringSubmatch(rest)
		if m == nil || fraction {
			return factValue{}, false
		}
		size, ok := secondsIn(m[2])
		if m[2] == "m" {
			size, ok = 60, true
		}
		if !ok || parts > 0 && size >= last {
			return factValue{}, false
		}
		n, _ := strconv.ParseFloat(m[1], 64)
		fraction = strings.Contains(m[1], ".")
		sum, last, res, parts = sum+n*size, size, resOf(m[1])*size, parts+1
		rest = strings.TrimSpace(rest[len(m[0]):])
	}
	return factValue{num: sum, res: res, form: timeSeconds}, parts >= 2
}

var (
	rangeSeparator = regexp.MustCompile(`\s*(?:[` + dashes + `]|\bto\b)\s*`)
	rangeBetween   = regexp.MustCompile(`(?i)^between\s+(.+?)\s+and\s+(.+)$`)

	timeEnd = regexp.MustCompile(`^(?:\d{1,2}:\d{2}(?::\d{2}(?:[.,]\d+)?)?(?:\s*(?:Z|UTC|GMT))?|\d+(?:\.\d+)?(\s*[A-Za-zµμ]+)?)$`)
)

func rangeEnds(kind FactKind, s string) (a, b factValue, ok bool) {
	if m := rangeBetween.FindStringSubmatch(s); m != nil {
		return endsOf(kind, m[1], m[2])
	}
	found := 0
	for _, m := range rangeSeparator.FindAllStringIndex(s, -1) {
		if m[0] == 0 {
			continue
		}
		if x, y, ok := endsOf(kind, s[:m[0]], s[m[1]:]); ok {
			if found++; found > 1 {
				return a, b, false
			}
			a, b = x, y
		}
	}
	return a, b, found == 1
}

func endsOf(kind FactKind, x, y string) (a, b factValue, ok bool) {
	if kind == FactKindTime {
		mx, my := timeEnd.FindStringSubmatch(strings.TrimSpace(x)), timeEnd.FindStringSubmatch(strings.TrimSpace(y))
		if mx == nil || my == nil {
			return a, b, false
		}
		if mx[1] == "" && my[1] != "" && !strings.Contains(x, ":") {
			x += my[1]
		}
	}
	a, ra := readStated(kind, x)
	b, rb := readStated(kind, y)
	if ra != readOne || rb != readOne {
		return a, b, false
	}
	if kind == FactKindValue && a.unit == "" {
		a.unit = b.unit
	}
	return a, b, a.unit == b.unit && a.form == b.form
}

var exponentDigits = regexp.MustCompile(`^\d+[eE]\d+$`)

func identifierEquivalent(accepted []factValue, tol tolerance, s string) bool {
	digits, hex := statedHexDigits(s)
	truth, isTruth := truthWords[strings.ToLower(s)]
	spelled := spellingOf(s)
	for _, k := range accepted {
		if m := keyCount.FindStringSubmatch(k.text); m != nil && m[1] != "" && hex && hexDigits(m[1]) == digits {
			return true
		}
		if t, ok := truthKeys[strings.ToLower(k.text)]; ok && isTruth && t == truth {
			return true
		}
		if agrees(FactKindIdentifier, factValue{text: spellingOf(k.text)}, factValue{text: spelled}, tol, false) {
			return true
		}
	}
	return false
}

func statedHexDigits(s string) (string, bool) {
	if d, ok := strings.CutPrefix(strings.ToLower(s), "0x"); ok {
		return hexDigits(d), bareHex.MatchString(d)
	}
	ok := bareHex.MatchString(s) && strings.ContainsAny(s, "0123456789") && strings.ContainsAny(strings.ToLower(s), "abcdef") && !exponentDigits.MatchString(s)
	return hexDigits(s), ok
}

func spellingOf(s string) string {
	r := []rune(s)
	for i := 1; i+1 < len(r); i++ {
		if (unicode.IsSpace(r[i]) || strings.ContainsRune(dashes, r[i])) && wordRune(r[i-1]) && wordRune(r[i+1]) {
			r[i] = '-'
		}
	}
	return string(r)
}

var (
	truthKeys  = map[string]bool{"true": true, "false": false}
	truthWords = map[string]bool{"true": true, "yes": true, "false": false, "no": false}
)

func hexDigits(d string) string {
	d = strings.TrimLeft(strings.ToLower(d), "0")
	if d == "" {
		return "0"
	}
	return d
}
