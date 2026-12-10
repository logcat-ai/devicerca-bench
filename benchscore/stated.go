// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type numeral struct {
	v      float64
	places int
}

func (n numeral) res() float64 { return math.Pow10(-n.places) }

func numeralOf(sign, hexDigits, decimal string) (numeral, error) {
	var n numeral
	if hexDigits != "" {
		u, err := strconv.ParseUint(hexDigits, 16, 63)
		if err != nil {
			return n, err
		}
		n.v = float64(u)
	} else {
		f, err := strconv.ParseFloat(decimal, 64)
		if err != nil {
			return n, err
		}
		n.v = f
		if _, frac, ok := strings.Cut(decimal, "."); ok {
			n.places = len(frac)
		}
	}
	if sign == "-" {
		n.v = -n.v
	}
	return n, nil
}

func resOf(decimal string) float64 {
	_, frac, _ := strings.Cut(decimal, ".")
	return math.Pow10(-len(frac))
}

func timestampRes(ts string) float64 {
	if m := timestampFraction.FindStringSubmatch(ts); m != nil {
		return math.Pow10(-len(m[1]))
	}
	return 1
}

func clockOf(hours, minutes, seconds string, utc bool) (factValue, bool) {
	h, _ := strconv.Atoi(hours)
	mi, _ := strconv.Atoi(minutes)
	s, res := 0.0, 60.0
	if seconds != "" {
		s, _ = strconv.ParseFloat(seconds, 64)
		res = resOf(seconds)
	}
	if h > 23 || mi > 59 || s >= 60 {
		return factValue{}, false
	}
	v := factValue{num: float64(h*3600+mi*60) + s, res: res, form: timeClock}
	if utc {
		v.zone = "UTC"
	}
	return v, true
}

var unitScale = map[string]struct {
	dim  string
	size float64
}{
	"ns": {"time", 1e-9}, "us": {"time", 1e-6}, "µs": {"time", 1e-6}, "μs": {"time", 1e-6}, "ms": {"time", 1e-3},
	"s": {"time", 1}, "min": {"time", 60}, "h": {"time", 3600},
	"Hz": {"frequency", 1}, "kHz": {"frequency", 1e3}, "MHz": {"frequency", 1e6}, "GHz": {"frequency", 1e9},
	"nW": {"power", 1e-9}, "uW": {"power", 1e-6}, "µW": {"power", 1e-6}, "μW": {"power", 1e-6}, "mW": {"power", 1e-3},
	"W": {"power", 1}, "kW": {"power", 1e3}, "MW": {"power", 1e6},
	"uV": {"voltage", 1e-6}, "µV": {"voltage", 1e-6}, "μV": {"voltage", 1e-6}, "mV": {"voltage", 1e-3}, "V": {"voltage", 1}, "kV": {"voltage", 1e3},
	"uA": {"current", 1e-6}, "µA": {"current", 1e-6}, "μA": {"current", 1e-6}, "mA": {"current", 1e-3}, "A": {"current", 1},
}

var timeWords = map[string]float64{
	"sec": 1, "secs": 1, "second": 1, "seconds": 1, "min": 60, "mins": 60, "minute": 60, "minutes": 60,
	"hr": 3600, "hrs": 3600, "hour": 3600, "hours": 3600, "day": 86400, "days": 86400,
	"msec": 1e-3, "msecs": 1e-3, "millisecond": 1e-3, "milliseconds": 1e-3, "microsecond": 1e-6, "microseconds": 1e-6,
	"nanosecond": 1e-9, "nanoseconds": 1e-9,
}

func unitSize(unit string) (dim string, size float64, ok bool) {
	if u, ok := unitScale[unit]; ok {
		return u.dim, u.size, true
	}
	if size, ok := timeWords[strings.ToLower(unit)]; ok {
		return "time", size, true
	}
	return "", 0, false
}

func unitFactors(stated, key string) (sf, kf float64, ok bool) {
	if stated == key {
		return 1, 1, true
	}
	sd, ss, sok := unitSize(stated)
	kd, ks, kok := unitSize(key)
	if !sok || !kok || sd != kd {
		return 0, 0, false
	}
	return ss, ks, true
}

func sameValue(kind FactKind, a, b factValue) bool {
	return agrees(kind, a, b, tolerance{}, false) && agrees(kind, b, a, tolerance{}, false)
}

func secondsIn(unit string) (float64, bool) {
	dim, size, ok := unitSize(unit)
	return size, ok && dim == "time"
}

type readResult int

const (
	readNone readResult = iota
	readOne
	readSeveral
)

func readStated(kind FactKind, raw string) (factValue, readResult) {
	s := unwrap(raw)
	switch kind {
	case FactKindIdentifier:
		if s == "" {
			return factValue{}, readNone
		}
		return factValue{text: s}, readOne
	case FactKindTime:
		return readTime(s)
	case FactKindCount, FactKindValue:
		m := statedQuantity.FindStringSubmatch(s)

		if m == nil || m[4] == "" && (m[2] != "" && m[5] != "" || m[3] == "0" && strings.HasPrefix(strings.ToLower(m[5]), "x")) ||
			exponentUnit.MatchString(m[5]) {
			return factValue{}, readNone
		}
		hexDigits := ""
		if m[2] != "" {
			hexDigits = m[2][2:]
		}
		n, err := numeralOf(m[1], hexDigits, groupSeparators.Replace(m[3]))
		if err != nil || math.IsInf(n.v, 0) {
			return factValue{}, readNone
		}
		if kind == FactKindCount {
			if n.places > 0 || n.v < 0 || m[5] != "" {
				return factValue{}, readNone
			}
			return factValue{num: n.v, res: 1}, readOne
		}
		return factValue{num: n.v, res: n.res(), unit: strings.TrimRight(m[5], unitTrailing)}, readOne
	}
	return factValue{}, readNone
}

var statedQuantity = regexp.MustCompile(`^([-+]?)(?:(0[xX][0-9a-fA-F]+)|(\d{1,3}(?:[,_]\d{3})+(?:\.\d+)?|\d+(?:\.\d+)?))(?:(\s*)([\p{L}%°]\S*))?$`)

var exponentUnit = regexp.MustCompile(`^[eE][-+]?\d`)

var wrappers = [][2]string{{"**", "**"}, {"`", "`"}, {"*", "*"}, {`"`, `"`}, {"'", "'"}, {"“", "”"}, {"‘", "’"}}

func unwrap(raw string) string {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "−", "-"))
	for stripped := true; stripped; {
		stripped = false
		for _, w := range wrappers {
			if len(s) >= len(w[0])+len(w[1]) && strings.HasPrefix(s, w[0]) && strings.HasSuffix(s, w[1]) {
				s, stripped = strings.TrimSpace(s[len(w[0]):len(s)-len(w[1])]), true
			}
		}
	}
	return s
}

var statedNumber = regexp.MustCompile(`[-+]?(?:0[xX][0-9a-fA-F]+|\d{1,3}(?:[,_]\d{3})+(?:\.\d+)?|\d+(?:\.\d+)?)`)

var groupSeparators = strings.NewReplacer(",", "", "_", "")

type literal struct {
	numeral
	end int
}

func numbersIn(s string) (lits []literal, exponent bool) {
	for _, m := range statedNumber.FindAllStringIndex(s, -1) {
		a, b := m[0], m[1]

		if (s[a] == '-' || s[a] == '+') && a > 0 {
			if r, _ := utf8.DecodeLastRuneInString(s[:a]); wordRune(r) {
				a++
			}
		}
		if joinedBefore(s, a) || joinedAfter(s, b) {
			continue
		}
		if b < len(s) && (s[b] == 'e' || s[b] == 'E') && digitAfterExponent(s[b+1:]) {
			exponent = true
			continue
		}
		text := s[a:b]
		sign, body := "", text
		if body[0] == '-' || body[0] == '+' {
			sign, body = body[:1], body[1:]
		}
		var n numeral
		var err error
		switch {
		case len(body) > 2 && (body[1] == 'x' || body[1] == 'X'):
			if b < len(s) && wordRune(rune(s[b])) {
				continue
			}
			n, err = numeralOf(sign, body[2:], "")
		case body == "0" && b < len(s) && (s[b] == 'x' || s[b] == 'X'):
			continue
		default:
			n, err = numeralOf(sign, "", groupSeparators.Replace(body))
		}
		if err != nil || math.IsInf(n.v, 0) {
			continue
		}
		lits = append(lits, literal{n, b})
	}
	return lits, exponent
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

func joinedBefore(s string, a int) bool {
	if a == 0 {
		return false
	}
	r, w := utf8.DecodeLastRuneInString(s[:a])
	if wordRune(r) {
		return true
	}
	if r == '.' || r == ',' || r == ':' {
		if p, _ := utf8.DecodeLastRuneInString(s[:a-w]); unicode.IsDigit(p) {
			return true
		}
		return r == '.'
	}
	return false
}

func joinedAfter(s string, b int) bool {
	if b >= len(s) {
		return false
	}
	r, w := utf8.DecodeRuneInString(s[b:])
	if unicode.IsDigit(r) || r == '_' {
		return true
	}
	if r == '.' || r == ',' || r == ':' {
		n, _ := utf8.DecodeRuneInString(s[b+w:])
		return unicode.IsDigit(n)
	}
	return false
}

func digitAfterExponent(s string) bool {
	s = strings.TrimLeft(s, "+-")
	return s != "" && s[0] >= '0' && s[0] <= '9'
}

const unitTrailing = ",;:.)]"

func unitAfter(rest string) string {
	f := strings.Fields(rest)
	if len(f) == 0 {
		return ""
	}
	return strings.TrimRight(f[0], unitTrailing)
}

var (
	statedTimestamp = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})`)

	statedDate = regexp.MustCompile(`((?:\d{4}-)?\d{2}-\d{2})\s+\d{1,2}:\d{2}`)

	statedClock = regexp.MustCompile(`(\d{1,2}):(\d{2})(?::(\d{2}(?:[.,]\d+)?))?`)
	meridiem    = regexp.MustCompile(`^\s*([AaPp])\.?[Mm]\.?`)
	utcMark     = regexp.MustCompile(`^\s*(?:Z|UTC|GMT)`)
	zoneOffset  = regexp.MustCompile(`^\s*([+-])(\d{2}):?(\d{2})`)
	zoneName    = regexp.MustCompile(`^\s*[A-Z]{2,5}`)
)

func clockSuffix(c factValue, hours string, rest string) (_ factValue, n int, ok bool) {
	unit := func(m []int) bool { return m != nil && !wordAt(rest, m[1]) }
	if m := meridiem.FindStringSubmatchIndex(rest); unit(m) {
		h, _ := strconv.Atoi(hours)
		if h < 1 || h > 12 {
			return c, 0, false
		}
		h %= 12
		if strings.EqualFold(rest[m[2]:m[3]], "p") {
			h += 12
		}
		orig, _ := strconv.Atoi(hours)
		c.num += float64(h-orig) * 3600
		n = m[1]
	}
	switch after := rest[n:]; {
	case unit(utcMark.FindStringIndex(after)):
		c.zone, n = "UTC", n+utcMark.FindStringIndex(after)[1]
	case zoneOffset.MatchString(after):
		m := zoneOffset.FindStringSubmatchIndex(after)
		if wordAt(after, m[1]) || strings.HasPrefix(after[m[1]:], ":") {
			return c, 0, false
		}
		hh, _ := strconv.Atoi(after[m[4]:m[5]])
		mm, _ := strconv.Atoi(after[m[6]:m[7]])
		offset := float64(hh*3600 + mm*60)
		if after[m[2]:m[3]] == "-" {
			offset = -offset
		}
		c.num = math.Mod(c.num-offset+secondsPerDay, secondsPerDay)
		c.zone, n = "UTC", n+m[1]
	case unit(zoneName.FindStringIndex(after)):
		return c, 0, false
	}
	return c, n, true
}

func findClocks(s string) (found []factValue, stated int, work []byte, ok bool) {
	work = []byte(s)
	blankOut := func(a, b int) {
		for i := a; i < b; i++ {
			work[i] = ' '
		}
	}
	for _, m := range statedTimestamp.FindAllStringIndex(s, -1) {
		if ts, err := time.Parse(time.RFC3339Nano, s[m[0]:m[1]]); err == nil {
			found = append(found, factValue{at: ts, form: timeTimestamp, res: timestampRes(s[m[0]:m[1]])})
		}
		blankOut(m[0], m[1])
	}
	stated = len(found)
	for _, m := range statedDate.FindAllStringSubmatchIndex(string(work), -1) {
		if !joinedBefore(string(work), m[2]) {
			blankOut(m[2], m[3])
		}
	}
	text := string(work)
	read := 0
	for _, m := range statedClock.FindAllStringSubmatchIndex(text, -1) {
		if m[0] < read || joinedBefore(text, m[0]) || joinedAfter(text, m[1]) {
			continue
		}
		seconds := ""
		if m[6] >= 0 {
			seconds = strings.Replace(text[m[6]:m[7]], ",", ".", 1)
		}
		end := m[1]
		if c, ok := clockOf(text[m[2]:m[3]], text[m[4]:m[5]], seconds, false); ok {
			stated++
			c, n, ok := clockSuffix(c, text[m[2]:m[3]], text[end:])
			if !ok {
				return found, stated, work, false
			}
			found, end = append(found, c), end+n
		}
		blankOut(m[0], end)
		read = end
	}
	return found, stated, work, true
}

func wordAt(s string, i int) bool {
	r, _ := utf8.DecodeRuneInString(s[i:])
	return i < len(s) && wordRune(r)
}

func readTime(s string) (factValue, readResult) {
	found, _, work, ok := findClocks(s)
	if !ok {
		return factValue{}, readNone
	}
	text := string(work)
	lits, exponent := numbersIn(text)
	if exponent {
		return factValue{}, readNone
	}
	for _, n := range lits {
		size := 1.0
		if u := unitAfter(text[n.end:]); u != "" {
			sz, ok := secondsIn(u)
			if !ok {
				return factValue{}, readNone
			}
			size = sz
		}
		found = append(found, factValue{num: n.v * size, res: n.res() * size, form: timeSeconds})
	}
	switch len(found) {
	case 0:
		return factValue{}, readNone
	case 1:
		return found[0], readOne
	default:
		return factValue{}, readSeveral
	}
}
