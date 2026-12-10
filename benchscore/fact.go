// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type StatedFact struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

type FactAsk struct {
	ID     string    `json:"id"`
	Kind   FactKind  `json:"kind"`
	Member string    `json:"member,omitempty"`
	Ask    string    `json:"ask"`
	Form   string    `json:"form,omitempty"`
	Forms  []AskForm `json:"forms,omitempty"`
}

type AskForm struct {
	Time string `json:"time,omitempty"`
	Zone string `json:"zone,omitempty"`
	Unit string `json:"unit,omitempty"`
}

var askTimeForms = map[timeForm]string{timeClock: "time_of_day", timeTimestamp: "timestamp", timeSeconds: "seconds"}

var postedTimeKinds = map[string]FactKind{askTimeForms[timeClock]: FactKindTime, askTimeForms[timeSeconds]: FactKindValue}

func (a FactAsk) PostedKind() string {
	if a.Kind != FactKindTime {
		return string(a.Kind)
	}
	var kind FactKind
	for _, f := range a.Forms {
		k, ok := postedTimeKinds[f.Time]
		if !ok || kind != "" && k != kind {
			return string(FactKindIdentifier)
		}
		kind = k
	}
	if kind == "" {
		return string(FactKindIdentifier)
	}
	return string(kind)
}

func (v factValue) askForm(kind FactKind) AskForm {
	if kind == FactKindTime {
		return AskForm{Time: askTimeForms[v.form], Zone: v.zone}
	}
	return AskForm{Unit: unitToken(v.unit)}
}

func unitToken(unit string) string {
	if unit == "" {
		return ""
	}
	return strings.Fields(unit)[0]
}

func (k Key) Asks() []FactAsk {
	out := make([]FactAsk, 0, len(k.Facts))
	for _, f := range k.Facts {
		out = append(out, f.ask())
	}
	return out
}

func (f Fact) ask() FactAsk {
	a := FactAsk{ID: f.ID, Kind: f.Kind, Member: f.Member, Ask: f.Ask}
	var names []string
	add := func(raw string) {
		if v, err := parseFactValue(f.Kind, raw); err == nil {
			if name := v.formName(f.Kind); name != "" && !slices.Contains(names, name) {
				names, a.Forms = append(names, name), append(a.Forms, v.askForm(f.Kind))
			}
		}
	}
	add(f.Value)
	for _, alt := range f.Alternates {
		add(alt)
	}
	a.Form = strings.Join(names, askFormSeparator)
	return a
}

const minAskedValueBytes = 3

func AsksStatingValues(k Key) []string {
	var out []string
	for _, f := range k.Facts {
		posed := strings.ToLower(f.ask().Phrased())
		for _, v := range append([]string{f.Value}, f.Alternates...) {
			v = strings.ToLower(strings.TrimSpace(v))
			if len(v) < minAskedValueBytes || v == "true" || v == "false" || !containsWord(posed, v) {
				continue
			}
			out = append(out, f.ID)
			break
		}
	}
	return out
}

func CheckAsksStateNoValue(k Key) error {
	if ids := AsksStatingValues(k); len(ids) > 0 {
		return fmt.Errorf("the asks of facts %s state the fact's value; an ask says what is asked, never its answer", strings.Join(ids, ", "))
	}
	return nil
}

func containsWord(s, w string) bool {
	word := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	for from := 0; ; {
		i := strings.Index(s[from:], w)
		if i < 0 {
			return false
		}
		i += from
		before, _ := utf8.DecodeLastRuneInString(s[:i])
		after, _ := utf8.DecodeRuneInString(s[i+len(w):])
		if (i == 0 || !word(before)) && (i+len(w) == len(s) || !word(after)) {
			return true
		}
		from = i + 1
	}
}

const askFormSeparator = ", or "

func (a FactAsk) Phrased() string {
	text := a.Ask
	if a.Member != "" {
		text += " Answer it of " + a.Member + "."
	}
	if a.Form != "" {
		text += " State it as " + a.Form + "."
	}
	return text
}

type FactResult string

const (
	FactResultUnknown   FactResult = ""
	FactResultCorrect   FactResult = "correct"
	FactResultWrong     FactResult = "wrong"
	FactResultNotStated FactResult = "not_stated"

	FactResultUnreadable FactResult = "unreadable"

	FactResultUnverified FactResult = "unverified"
)

func AllFactResults() []FactResult {
	return []FactResult{FactResultUnknown, FactResultCorrect, FactResultWrong, FactResultNotStated, FactResultUnreadable, FactResultUnverified}
}

var factGrammar = map[FactKind]string{
	FactKindCount: `value: a non-negative integer, decimal or 0x-prefixed hex (a leading zero is decimal). tolerance: "" or a non-negative integer (±N).`,
	FactKindTime: `value: HH:MM:SS[.frac] (time of day, compared around midnight; a trailing "Z" or " UTC" declares the clock UTC), ` +
		`an RFC 3339 timestamp, or seconds ("12.5", "12.5s", "12.5 s"); an answer must use the key's form, except as the equivalent forms allow. tolerance: "" or a duration ("500ms", "2s").`,
	FactKindValue: `value: a number (decimal or 0x-prefixed hex) and an optional unit ("-97.5 dBm"); units compare exactly, so "mW" is not "MW", ` +
		`except that units of time, frequency, power, voltage and current convert within their dimension. ` +
		`tolerance: "" or a non-negative number in the value's unit, or a percentage ("5%").`,
	FactKindIdentifier: `value: any text, compared trimmed. tolerance: "" (exact), "casefold", ` +
		`"numeric" (the whole value compared as an integer across 0x hex and decimal, zero padding ignored), or "casefold,numeric".`,
}

const StatedValueReading = `A stated value is read as exactly one value of its fact's kind, or it is unreadable: returned to whoever wrote it, never scored. ` +
	`Surrounding markup (backticks, emphasis, quotes) is ignored. ` +
	`A count is the number alone: with any word, unit, sign, bound or approximation beside it ("at least [n]", "[n]+", "~[n]", "[n] [items]") it is unreadable. ` +
	`A value is the number and at most one unit written after it, nothing else. ` +
	`A number is decimal or 0x-prefixed hex (a leading zero is decimal), may be grouped in threes by commas or underscores ("1,024", "1_024") but never by spaces, and is never in exponent form. ` +
	`Units of time, frequency, power, voltage and current convert within their dimension, a time unit spelled as a word included; every other unit, decibel units included, must match exactly, case included. ` +
	`A time may sit among words, but a number in a unit that is no time unit is unreadable, as is any time with two or more values in it. ` +
	`A time of day may follow a date, which is dropped; AM and PM convert to the 24-hour clock, and a numeric offset converts to UTC, while a zone's name is unreadable. ` +
	`One marked Z, UTC or GMT, or converted, matches only a key time of day declared UTC, and an unmarked one only a key time of day on the artifact's own clock; a timestamp or a relative time never matches a time of day. ` +
	`Where the key authors no tolerance, a value stated to another precision matches when it rounds to the key's value at the key's own precision: within half a unit of the key's last digit.`

const FormEquivalences = `A stated value the reading does not match to its key is correct when it is the key's value in one of these forms, and is otherwise scored as the reading leaves it: a form never makes a value wrong or unreadable. ` +
	`A count written wholly in English number words below a million ("twelve", "one hundred and five"), a hundred taken only by a single digit's word, reads as its number, and "none", "no" or "zero" alone as 0. ` +
	`A count, value or time the reading does not read as exactly one value may be a range ("[a]–[b]", "[a] to [b]", "between [a] and [b]"): its ends are bare values of one form and one unit, a first end with no unit taking the second's, and it matches when both ends match the key's value, or both match one alternate, each within the key's tolerance or at its precision, so the whole range lies within what the key permits, a time of day's running forward from its first end to its second; no key asks for a range, so any wider one is left as the reading leaves it. ` +
	`Where the key's identifier is 0x-prefixed hex, hex digits stated with the 0x, or without it when they hold both a decimal digit and a letter a–f and are not shaped as an exponent, match when they are the key's digits, case and leading zeros aside. ` +
	`Where the key's identifier is true or false, in any case, "yes" or "true" and "no" or "false" match the same truth, in any case. ` +
	`An identifier matches a spelling of it that differs only in which space, hyphen or dash separates its words, one for one; an underscore is part of a name, and case is compared as the key's tolerance says. ` +
	`Against a time-of-day key, a value opening with a date and a time (an RFC 3339 timestamp, or a log's date before its time by a space or a "T", in year-month-day, day-month-year, month-name or numeric month-day form, a numeric date's month and day a calendar's) reads as its time of day, its zone as written: Z, UTC, GMT or an offset is UTC, and none is the artifact's own clock. ` +
	`Against a timestamp key, a log's own date written year first, then its time and a zone (Z, UTC, GMT or an offset), reads as the instant it names; one with no year or no zone names none, since the scorer guesses neither. ` +
	`A relative time written in several time units, largest first, each once ("[n] min [n] s", "[n]h[n]m"), reads as their sum, and so does a value in a time unit. A relative time is compared only with a key's own relative time, its value or an alternate, and is never converted to a time of day or a timestamp: the scorer knows no anchor to convert by. ` +
	`No count is summed from parts: no fact kind states that its value totals others.`

func (k FactKind) Grammar() string { return factGrammar[k] }

const (
	MaxFactAskBytes    = 512
	MaxStatedFactBytes = MaxFactValueBytes
)

var (
	clockValue   = regexp.MustCompile(`^(\d{1,2}):(\d{2}):(\d{2}(?:\.\d+)?)(Z| UTC)?$`)
	plainDecimal = regexp.MustCompile(`^[-+]?\d+(?:\.\d+)?$`)

	keyNumber = regexp.MustCompile(`^([-+]?)(?:0[xX]([0-9a-fA-F]+)|(\d+(?:\.\d+)?))`)
	keyCount  = regexp.MustCompile(`^(?:0[xX]([0-9a-fA-F]+)|(\d+))$`)

	notAUnit = regexp.MustCompile(`^(?:[eE][-+]?\d|[,_.\d])`)

	timestampFraction = regexp.MustCompile(`:\d{2}(?:\.(\d+))?(?:[zZ]|[+-]\d{2}:\d{2})$`)
)

type timeForm int

const (
	timeNone timeForm = iota
	timeClock
	timeTimestamp
	timeSeconds
)

type factValue struct {
	num float64

	res  float64
	at   time.Time
	form timeForm

	zone string
	unit string
	text string
}

func (v factValue) formName(kind FactKind) string {
	switch kind {
	case FactKindTime:
		switch v.form {
		case timeClock:
			if v.zone != "" {
				return "HH:MM:SS time of day, " + v.zone
			}
			return "HH:MM:SS time of day on the artifact's own clock (no zone marker)"
		case timeTimestamp:
			return "RFC 3339 timestamp"
		case timeSeconds:
			return "seconds"
		}
	case FactKindValue:
		if v.unit == "" {
			return "a number with no unit"
		}
		return numberInUnit + unitToken(v.unit)
	}
	return ""
}

const numberInUnit = "a number in "

func parseFactValue(kind FactKind, raw string) (factValue, error) {
	v := strings.TrimSpace(raw)
	switch kind {
	case FactKindCount:
		m := keyCount.FindStringSubmatch(v)
		if m == nil {
			return factValue{}, fmt.Errorf("count %q is not a non-negative integer", clip(v, 64))
		}
		n, err := numeralOf("", m[1], m[2])
		if err != nil {
			return factValue{}, fmt.Errorf("count %q is not a non-negative integer", clip(v, 64))
		}
		return factValue{num: n.v, res: 1}, nil
	case FactKindTime:
		if m := clockValue.FindStringSubmatch(v); m != nil {
			c, ok := clockOf(m[1], m[2], m[3], m[4] != "")
			if !ok {
				return factValue{}, fmt.Errorf("time of day %q is out of range", clip(v, 64))
			}
			return c, nil
		}
		if ts, err := time.Parse(time.RFC3339Nano, v); err == nil {
			return factValue{at: ts, form: timeTimestamp, res: timestampRes(v)}, nil
		}
		secs := strings.TrimSpace(strings.TrimSuffix(v, "s"))
		s, err := strconv.ParseFloat(secs, 64)
		if !plainDecimal.MatchString(secs) || err != nil || math.IsInf(s, 0) {
			return factValue{}, fmt.Errorf("time %q is none of HH:MM:SS, an RFC 3339 timestamp or plain decimal seconds", clip(v, 64))
		}
		return factValue{num: s, res: resOf(secs), form: timeSeconds}, nil
	case FactKindValue:
		m := keyNumber.FindStringSubmatch(v)
		if m == nil {
			return factValue{}, fmt.Errorf("value %q does not start with a number", clip(v, 64))
		}
		n, err := numeralOf(m[1], m[2], m[3])
		rest := v[len(m[0]):]
		unit := strings.TrimSpace(rest)

		if err != nil || math.IsInf(n.v, 0) || notAUnit.MatchString(unit) || m[3] == "0" && strings.HasPrefix(strings.ToLower(rest), "x") {
			return factValue{}, fmt.Errorf("value %q is not a plain decimal or 0x hex number and an optional unit", clip(v, 64))
		}
		return factValue{num: n.v, res: n.res(), unit: unit}, nil
	case FactKindIdentifier:

		if v = unwrap(v); v == "" {
			return factValue{}, errors.New("identifier is blank")
		}
		return factValue{text: v}, nil
	default:
		return factValue{}, fmt.Errorf("fact kind %q has no grammar", clip(string(kind), 64))
	}
}

type tolerance struct {
	abs, rel float64
	dur      time.Duration
	casefold bool

	numeric bool
}

func parseTolerance(kind FactKind, raw string) (tolerance, error) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return tolerance{}, nil
	}
	switch kind {
	case FactKindCount:
		n, err := strconv.ParseUint(t, 10, 63)
		if err != nil {
			return tolerance{}, fmt.Errorf("count tolerance %q is not a non-negative integer", clip(t, 64))
		}
		return tolerance{abs: float64(n)}, nil
	case FactKindTime:
		d, err := time.ParseDuration(t)
		if err != nil || d < 0 {
			return tolerance{}, fmt.Errorf("time tolerance %q is not a non-negative duration such as 500ms or 2s", clip(t, 64))
		}
		return tolerance{dur: d}, nil
	case FactKindValue:
		p, percent := strings.CutSuffix(t, "%")
		p = strings.TrimSpace(p)
		r, err := strconv.ParseFloat(p, 64)
		if !plainDecimal.MatchString(p) || err != nil || r < 0 || math.IsInf(r, 0) {
			return tolerance{}, fmt.Errorf("value tolerance %q is not a non-negative plain decimal or a percentage", clip(t, 64))
		}
		if percent {
			return tolerance{rel: r / 100}, nil
		}
		return tolerance{abs: r}, nil
	case FactKindIdentifier:
		var tol tolerance
		for _, flag := range strings.Split(t, ",") {
			switch flag = strings.TrimSpace(flag); {
			case flag == "casefold" && !tol.casefold:
				tol.casefold = true
			case flag == "numeric" && !tol.numeric:
				tol.numeric = true
			default:
				return tolerance{}, fmt.Errorf("identifier tolerance %q; it is \"casefold\", \"numeric\" or both, comma-separated, each once", clip(t, 64))
			}
		}
		return tol, nil
	default:
		return tolerance{}, fmt.Errorf("fact kind %q has no tolerance grammar", clip(string(kind), 64))
	}
}

const secondsPerDay = 24 * 3600

func (f Fact) CommandOutput(out string) string {
	out = strings.TrimSpace(out)
	key, err := parseFactValue(f.Kind, f.Value)
	if err != nil {
		return out
	}
	switch f.Kind {
	case FactKindValue:
		if got, read := readStated(f.Kind, out); read == readOne && got.unit == "" && key.unit != "" {
			return out + " " + key.unit
		}
	case FactKindIdentifier:
		tol, err := parseTolerance(f.Kind, f.Tolerance)
		decimal := err == nil && tol.numeric && bareDigits.MatchString(out)
		if strings.HasPrefix(strings.ToLower(key.text), "0x") && bareHex.MatchString(out) && !decimal {
			return key.text[:2] + out
		}
	}
	return out
}

var (
	bareHex    = regexp.MustCompile(`^[0-9A-Fa-f]+$`)
	bareDigits = regexp.MustCompile(`^[0-9]+$`)
)

func ScoreFact(f Fact, stated *StatedFact) FactResult { return scoreFact(f, stated, true) }

func ScoreOutput(f Fact, out string) FactResult {
	return scoreFact(f, &StatedFact{ID: f.ID, Value: f.CommandOutput(out)}, false)
}

func scoreFact(f Fact, stated *StatedFact, forms bool) FactResult {
	key, err := parseFactValue(f.Kind, f.Value)
	if err != nil {
		return FactResultUnknown
	}
	tol, err := parseTolerance(f.Kind, f.Tolerance)
	if err != nil {
		return FactResultUnknown
	}
	accepted := []factValue{key}
	for _, a := range f.Alternates {
		v, err := parseFactValue(f.Kind, a)
		if err != nil {
			return FactResultUnknown
		}
		accepted = append(accepted, v)
	}
	if stated == nil || blank(stated.Value) {
		return FactResultNotStated
	}
	matchAt := func(i int, got factValue) bool {
		want, t := accepted[i], tol
		if i > 0 {
			want, t = asKeyAt(f.Kind, key, want, tol)
		}
		return agrees(f.Kind, want, got, t, blank(f.Tolerance))
	}
	got, read := readStated(f.Kind, stated.Value)
	switch {
	case read == readOne && matchesAny(accepted, matchAt, got):
		return FactResultCorrect
	case forms && equivalent(f.Kind, accepted, tol, unwrap(stated.Value), read, matchAt):
		return FactResultCorrect
	case read != readOne:
		return FactResultUnreadable
	}
	return FactResultWrong
}

func asKeyAt(kind FactKind, key, alt factValue, tol tolerance) (factValue, tolerance) {
	scale := 1.0
	if kind == FactKindValue {
		af, kf, ok := unitFactors(alt.unit, key.unit)
		if !ok {
			tol.abs = 0
			return alt, tol
		}
		scale = kf / af
		tol.abs *= scale
	}
	alt.res = min(alt.res, key.res*scale)
	return alt, tol
}

func agrees(kind FactKind, key, got factValue, tol tolerance, precise bool) bool {
	switch kind {
	case FactKindIdentifier:
		if got.text == key.text || tol.casefold && strings.EqualFold(got.text, key.text) {
			return true
		}
		g, gok := integerOf(got.text)
		k, kok := integerOf(key.text)
		return tol.numeric && gok && kok && g == k
	case FactKindCount:
		return math.Abs(got.num-key.num) <= tol.abs
	case FactKindTime:
		if got.form != key.form {
			return false
		}
		switch key.form {
		case timeTimestamp:
			d := got.at.Sub(key.at)
			if d == math.MinInt64 || d == math.MaxInt64 {
				return false
			}
			d = max(d, -d)
			return d <= tol.dur || precise && atKeyPrecision(d.Seconds(), key.res)
		case timeClock:

			if got.zone != key.zone {
				return false
			}
			diff := math.Abs(got.num - key.num)
			diff = min(diff, secondsPerDay-diff)
			return diff <= tol.dur.Seconds() || precise && atKeyPrecision(diff, key.res)
		default:
			diff := math.Abs(got.num - key.num)
			return within(diff, tol.dur.Seconds(), key.num) || precise && atKeyPrecision(diff, key.res)
		}
	case FactKindValue:
		gf, kf, ok := unitFactors(got.unit, key.unit)
		if !ok {
			return false
		}
		k := key.num * kf
		diff := math.Abs(got.num*gf - k)
		return within(diff, max(tol.abs*kf, tol.rel*math.Abs(k)), k) || precise && atKeyPrecision(diff, key.res*kf)
	}
	return false
}

func integerOf(s string) (float64, bool) {
	m := keyCount.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	n, err := numeralOf("", m[1], m[2])
	return n.v, err == nil
}

func within(diff, allowed, key float64) bool {
	return diff <= allowed+1e-9*math.Abs(key)
}

func atKeyPrecision(diff, keyRes float64) bool {
	return diff < keyRes/2*(1-1e-9)
}

func validateStatedFacts(facts []StatedFact) error {
	if len(facts) > MaxFacts {
		return fmt.Errorf("answer states %d facts, limit %d", len(facts), MaxFacts)
	}
	seen := map[string]bool{}
	for i, f := range facts {
		switch {
		case blank(f.ID):
			return fmt.Errorf("facts[%d] has no id", i)
		case len(f.ID) > MaxFactIDBytes:
			return fmt.Errorf("facts[%d] id is %d bytes, limit %d", i, len(f.ID), MaxFactIDBytes)
		case seen[f.ID]:
			return fmt.Errorf("facts[%d] id %q is stated twice", i, clip(f.ID, 64))
		case blank(f.Value):
			return fmt.Errorf("facts[%d] (%s) has no value; leave out a fact you did not establish", i, clip(f.ID, 64))
		case len(f.Value) > MaxStatedFactBytes:
			return fmt.Errorf("facts[%d] value is %d bytes, limit %d", i, len(f.Value), MaxStatedFactBytes)
		}
		seen[f.ID] = true
	}
	return nil
}
