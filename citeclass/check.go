// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package citeclass

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcabridge"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

type Input struct {
	Name, CorpusID, SHA256 string
	Dependency             bool
}

const (
	WhyMember   = "member_no_input"
	WhyNoReader = "no_capture_reader"
	WhyInput    = "input_unreadable"
	WhySpan     = "span_too_large"
	WhyBudget   = "over_budget"
	WhyBound    = "over_bound"
	WhySearch   = "search_bound"
	WhyPath     = "path_not_found"
	WhyNotText  = "not_text"
)

const (
	maxSpanLines    = 500
	maxWindowBytes  = 1 << 20
	maxWindowsBytes = 16 << 20
	maxReadBytes    = 4 << 30
	maxSearchWork   = 32 << 30
)

type Limits struct {
	Read, Search int64
	Windows      int
}

func DefaultLimits() Limits {
	return Limits{Read: maxReadBytes, Search: maxSearchWork, Windows: maxWindowsBytes}
}

type Unit struct {
	Names []string
	Text  io.Reader
	Why   string
	More  bool
}

var ErrReadBound = errors.New("the bound on bytes read was reached")

type Texts interface {
	Open(in Input) (string, error)
	Walk(path string, visit func(Unit) (bool, error)) error
}

type Reader func(read int64) Texts

func Check(doc rcacontract.Document, inputs []Input, r Reader) (benchscore.CitationTally, error) {
	t := benchscore.NewCitationTally()
	for _, c := range ClassesUnder(doc, inputs, r, DefaultLimits()) {
		if err := t.Count(c.CitationCheck); err != nil {
			return t, err
		}
	}
	return t, nil
}

type Classed struct {
	ID string
	benchscore.CitationCheck
	Unfound bool
}

func Classes(doc rcacontract.Document, inputs []Input, r Reader) []Classed {
	return ClassesUnder(doc, inputs, r, DefaultLimits())
}

func ClassesUnder(doc rcacontract.Document, inputs []Input, r Reader, lim Limits) []Classed {
	var out []Classed
	for _, c := range check(doc, inputs, r, lim).cites {
		out = append(out, Classed{ID: c.id, CitationCheck: c.CitationCheck, Unfound: slices.Contains(c.found, false)})
	}
	return out
}

type cite struct {
	benchscore.CitationCheck
	id         string
	start, end int
	lined      bool
	pieces     []string
	cut        bool
	path       string

	input int
	all   bool

	windows   []*window
	held      int
	tooLarge  bool
	evicted   bool
	seen      bool
	textSeen  bool
	linesWhy  string
	found     []bool
	searched  bool
	searchWhy string

	scopeWhy string

	quote   string
	alt     []piece
	words   []string
	rung    benchscore.CitationClass
	rungWhy string
	scope   *ladder
}

func (c *cite) done() bool { return c.Class != benchscore.CitationUnknown }

func (c *cite) set(class benchscore.CitationClass, why string, off int) {
	c.CitationCheck = benchscore.CitationCheck{Class: class, Why: why, OffBy: off}
}

func (c *cite) key() string {
	return fmt.Sprintf("%d\x01%d\x01%d\x01%s\x01%s", c.input, c.start, c.end, c.path, strings.Join(c.pieces, "\x00"))
}

type checked struct {
	cites []*cite
}

type state struct {
	checked
	inputs []Input
	texts  Texts
	lim    Limits
	held   int
	work   int64
}

func check(doc rcacontract.Document, inputs []Input, r Reader, lim Limits) checked {
	s := &state{inputs: inputs, lim: lim}
	if r != nil {
		s.texts = r(lim.Read)
	}
	members := rcabridge.MembersOf(doc)
	for _, e := range doc.Evidence {
		kind, cites := rcabridge.CitationKindOf(e.At.Kind)
		if !cites {
			continue
		}
		c := &cite{input: -1, id: e.ID}
		s.cites = append(s.cites, c)
		pieces, cut := piecesOf(e)
		switch {
		case kind != benchscore.CitationLineSpan:
			c.set(benchscore.CitationNotLineSpan, "", 0)
			continue
		case len(pieces) == 0:
			c.set(benchscore.CitationUnquoted, "", 0)
			continue
		}
		c.pieces, c.cut, c.path, c.quote = pieces, cut, e.At.Path, e.Quote
		c.start, c.end = e.At.Start, e.At.End
		c.lined = c.start >= 1 && c.end >= c.start
		c.tooLarge = c.lined && c.end-c.start >= maxSpanLines
		c.found = make([]bool, len(pieces))
		if e.At.Member == "" {
			c.all = true
			c.input, _ = inputFor(members, inputs, "")
		} else if in, ok := inputFor(members, inputs, e.At.Member); ok {
			c.input = in
		} else {
			c.set(benchscore.CitationNotChecked, WhyMember, 0)
			continue
		}
		if s.texts == nil {
			c.set(benchscore.CitationNotChecked, WhyNoReader, 0)
		}
	}
	s.readLines()
	for _, c := range s.cites {
		s.classByLines(c)
	}
	s.search()
	for _, c := range s.cites {
		if s.absentScope(c) {
			c.alt, c.words = reshapedPieces(c.quote), wordsOf(c.quote)
			c.windowLadder()
		}
	}
	s.ladderSearch()
	for _, c := range s.cites {
		s.finish(c)
	}
	return s.checked
}

func (s *state) absentScope(c *cite) bool {
	return !c.done() && slices.Contains(c.found, false) && c.searchWhy == "" &&
		(c.lined && c.input >= 0 && c.textSeen && c.linesWhy == "" || (!c.lined || c.input < 0) && c.searched)
}

func (c *cite) windowLadder() {
	if !c.lined || len(c.windows) == 0 {
		return
	}
	lad := newLadder(c.alt, c.words)
	for _, w := range c.windows {
		if !w.complete {
			continue
		}
		slots := slotsOf(w.text, w.lo)
		if len(c.alt) > 0 && inOrder(c.alt, slots) {
			c.rung = benchscore.CitationReshaped
			return
		}
		for _, sl := range slots {
			lad.see(c.alt, sl)
		}
	}
	switch {
	case lad.oneValueOff():
		c.rung = benchscore.CitationValueMismatch
	case lad.paraphrased():
		c.rung = benchscore.CitationParaphrase
	}
}

func (s *state) ladderSearch() {
	for in := range s.inputs {
		var cites []*cite
		for _, c := range s.cites {
			if c.rung == benchscore.CitationUnknown && c.rungWhy == "" && s.absentScope(c) && (c.all || c.input == in) &&
				(len(c.alt) > 0 || !c.lined && len(c.words) > 0) {
				if c.scope == nil {
					var words []string
					if !c.lined {
						words = c.words
					}
					c.scope = newLadder(c.alt, words)
				}
				cites = append(cites, c)
			}
		}
		if len(cites) == 0 {
			continue
		}
		fail := func(why string) {
			for _, c := range cites {
				c.rungWhy = cmp.Or(c.rungWhy, why)
			}
		}
		path, err := s.open(in)
		if err != nil {
			fail(WhyInput)
			continue
		}
		err = s.texts.Walk(path, func(u Unit) (bool, error) {
			if u.Text == nil {
				return true, nil
			}
			return s.scanLines(u.Text, cites)
		})
		switch {
		case errors.Is(err, ErrReadBound):
			fail(WhyBound)
		case errors.Is(err, errSearchBound):
			fail(WhySearch)
		case err != nil:
			fail(WhyInput)
		}
	}
	for _, c := range s.cites {
		switch {
		case c.scope == nil || c.rung != benchscore.CitationUnknown || c.rungWhy != "":
		case c.scope.reshapedAll():
			c.rung = benchscore.CitationReshaped
		case !c.lined && c.scope.oneValueOff():
			c.rung = benchscore.CitationValueMismatch
		case !c.lined && c.scope.paraphrased():
			c.rung = benchscore.CitationParaphrase
		}
	}
}

func (s *state) scanLines(text io.Reader, cites []*cite) (bool, error) {
	br := bufio.NewReaderSize(text, 64<<10)
	var r rejoiner
	var line []byte
	n := 0
	for {
		chunk, err := br.ReadSlice('\n')
		if len(line) <= maxWindowBytes {
			line = append(line, chunk...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if len(line) > 0 {
			n++
			l := parseLine(normalSpacing(string(line)))
			line = line[:0]
			s.work += int64(len(l.raw)+1) * int64(len(cites))
			if s.work > s.lim.Search {
				return false, errSearchBound
			}
			sl := slot{first: n, last: n, line: l, tokens: strings.Fields(l.raw)}
			recs := r.add(n, l)
			for _, c := range cites {
				c.scope.see(c.alt, sl)
				for _, rec := range recs {
					c.scope.see(c.alt, rec)
				}
			}
		}
		switch {
		case err == nil:
		case errors.Is(err, io.EOF):
			return slices.ContainsFunc(cites, func(c *cite) bool { return !c.scope.reshapedAll() }), nil
		default:
			return false, err
		}
	}
}

func piecesOf(e rcacontract.Evidence) ([]string, bool) {
	if !rcabridge.Quoted(e) {
		return nil, false
	}
	q := collapse(e.Quote)
	if e.QuoteState != rcacontract.QuoteTruncated {
		if q == "" {
			return nil, false
		}
		return []string{q}, false
	}
	var out []string
	for _, p := range strings.FieldsFunc(strings.ReplaceAll(q, "...", "…"), func(r rune) bool { return r == '…' }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out, true
}

func Cited(doc rcacontract.Document) []rcacontract.Evidence {
	var out []rcacontract.Evidence
	for _, e := range doc.Evidence {
		if _, cites := rcabridge.CitationKindOf(e.At.Kind); cites {
			out = append(out, e)
		}
	}
	return out
}

func PiecesOf(e rcacontract.Evidence) ([]string, bool) { return piecesOf(e) }

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

func Collapse(s string) string { return collapse(s) }

func (s *state) open(in int) (string, error) {
	return s.texts.Open(s.inputs[in])
}

type window struct {
	c        *cite
	lo, hi   int
	text     []string
	bytes    int
	lines    int
	complete bool
}

func (s *state) readLines() {
	byInput := map[int][]*cite{}
	for _, c := range s.cites {
		if !c.done() && c.lined && c.input >= 0 {
			byInput[c.input] = append(byInput[c.input], c)
		}
	}
	for _, in := range slices.Sorted(maps.Keys(byInput)) {
		cites := byInput[in]
		fail := func(why string) {
			for _, c := range cites {
				c.linesWhy = cmp.Or(c.linesWhy, why)
			}
		}
		path, err := s.open(in)
		if err != nil {
			fail(WhyInput)
			continue
		}
		err = s.texts.Walk(path, func(u Unit) (bool, error) {
			var ws []*window
			for _, c := range cites {
				if c.evicted || !matches(c.path, u.Names) {
					continue
				}
				c.seen = true
				if u.Text == nil {
					continue
				}
				c.textSeen = true
				if c.tooLarge {
					continue
				}
				w := &window{c: c, lo: max(1, c.start-benchscore.MaxCitationOffBy), hi: c.end + benchscore.MaxCitationOffBy}
				c.windows = append(c.windows, w)
				ws = append(ws, w)
			}
			if len(ws) > 0 {
				if err := s.lines(u.Text, ws); err != nil {
					return false, err
				}
			}
			return u.More || slices.ContainsFunc(cites, func(c *cite) bool { return c.path == "" || !c.seen }), nil
		})
		switch {
		case errors.Is(err, ErrReadBound):
			fail(WhyBound)
		case err != nil:
			fail(WhyInput)
		}
	}
}

func (s *state) lines(text io.Reader, ws []*window) error {
	last := 0
	for _, w := range ws {
		last = max(last, w.hi)
	}
	br := bufio.NewReaderSize(text, 64<<10)
	var line []byte
	n, open, held := 0, false, false
	for {
		chunk, err := br.ReadSlice('\n')
		if len(chunk) > 0 && !open {
			n, open, line = n+1, true, line[:0]
			held = slices.ContainsFunc(ws, func(w *window) bool { return w.lo <= n && n <= w.hi && !w.c.evicted && !w.c.tooLarge })
		}
		if held && len(line) <= maxWindowBytes {
			line = append(line, chunk...)
		}
		ended := err == nil || open && errors.Is(err, io.EOF)
		if ended && open {
			open = false
			if held {
				s.hold(ws, n, collapse(string(line)))
			}
			if n == last {
				for _, w := range ws {
					w.complete = true
				}
				return nil
			}
		}
		switch {
		case err == nil, errors.Is(err, bufio.ErrBufferFull):
		case errors.Is(err, io.EOF):
			for _, w := range ws {
				w.lines, w.complete = n, true
			}
			return nil
		default:
			return err
		}
	}
}

func (s *state) hold(ws []*window, n int, line string) {
	for _, w := range ws {
		c := w.c
		if n < w.lo || n > w.hi || c.evicted || c.tooLarge {
			continue
		}
		w.text = append(w.text, line)
		w.bytes += len(line) + 1
		c.held += len(line) + 1
		s.held += len(line) + 1
		if w.bytes > maxWindowBytes {
			c.tooLarge = true
			s.drop(c)
		}
	}
	for s.held > s.lim.Windows {
		var most *cite
		for _, c := range s.cites {
			if c.held > 0 && (most == nil || c.held > most.held || c.held == most.held && c.key() > most.key()) {
				most = c
			}
		}
		most.evicted = true
		s.drop(most)
	}
}

func (s *state) drop(c *cite) {
	s.held -= c.held
	c.held, c.windows = 0, nil
}

func (s *state) classByLines(c *cite) {
	if c.done() || len(c.windows) == 0 {
		return
	}
	best := -1
	for _, w := range c.windows {
		if !w.complete {
			continue
		}
		if d := w.offBy(); d >= 0 && (best < 0 || d < best) {
			best = d
		}
	}
	switch {
	case best == 0:
		c.set(benchscore.CitationOnLines, "", 0)
	case c.linesWhy != "":
	case best > 0 && best <= benchscore.CitationNearLines:
		c.set(benchscore.CitationNear, "", best)
	case best > 0:
		c.set(benchscore.CitationElsewhere, "", best)
	}
}

func (w *window) offBy() int {
	c := w.c
	past := 0
	if w.lines > 0 && c.end > w.lines {
		past = c.end - w.lines
	}
	joined, starts := w.joined()
	lineAt := func(off int) int {
		i, _ := slices.BinarySearchFunc(starts, off, func(s lineStart, off int) int { return cmp.Compare(s.off, off+1) })
		return starts[i-1].line
	}
	best := -1
	if !c.cut {
		q := c.pieces[0]
		for from := 0; ; {
			i := strings.Index(joined[from:], q)
			if i < 0 {
				break
			}
			i += from
			from = i + 1
			a, b := lineAt(i), lineAt(i+len(q)-1)
			if d := max(c.start-a, b-c.end, past, 0); best < 0 || d < best {
				best = d
			}
		}
	} else {
		for d := past; d <= benchscore.MaxCitationOffBy && best < 0; d++ {
			if w.inOrder(c.start-d, c.end+d) {
				best = d
			}
		}
	}
	if best > benchscore.MaxCitationOffBy {
		return -1
	}
	return best
}

type lineStart struct{ off, line int }

func (w *window) joined() (string, []lineStart) {
	var b strings.Builder
	var starts []lineStart
	for i, l := range w.text {
		if l == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		starts = append(starts, lineStart{b.Len(), w.lo + i})
		b.WriteString(l)
	}
	return b.String(), starts
}

func (w *window) inOrder(lo, hi int) bool {
	var lines []string
	for i, l := range w.text {
		if n := w.lo + i; n >= lo && n <= hi && l != "" {
			lines = append(lines, l)
		}
	}
	return PiecesInOrder(strings.Join(lines, " "), w.c.pieces)
}

func PiecesInOrder(text string, pieces []string) bool {
	for _, p := range pieces {
		i := strings.Index(text, p)
		if i < 0 {
			return false
		}
		text = text[i+len(p):]
	}
	return true
}

func (s *state) search() {
	scoped := func(c *cite, in int) bool { return c.all || c.input == in }
	for in := range s.inputs {
		var cites []*cite
		for _, c := range s.cites {
			if !c.done() && scoped(c, in) && slices.Contains(c.found, false) {
				cites = append(cites, c)
			}
		}
		if len(cites) == 0 {
			continue
		}
		fail := func(why string) {
			for _, c := range cites {
				if slices.Contains(c.found, false) {
					c.searchWhy = cmp.Or(c.searchWhy, why)
				}
			}
		}
		path, err := s.open(in)
		if err != nil {
			fail(WhyInput)
			continue
		}
		err = s.texts.Walk(path, func(u Unit) (bool, error) {
			if u.Text == nil {
				for _, c := range cites {
					if c.path == "" || matches(c.path, u.Names) {
						c.scopeWhy = cmp.Or(c.scopeWhy, u.Why)
					}
				}
				return true, nil
			}
			for _, c := range cites {
				c.searched = true
			}
			return s.scan(u.Text, cites)
		})
		switch {
		case errors.Is(err, ErrReadBound):
			fail(WhyBound)
		case errors.Is(err, errSearchBound):
			fail(WhySearch)
		case err != nil:
			fail(WhyInput)
		}
	}
}

var errSearchBound = errors.New("the bound on searching was reached")

func (s *state) scan(text io.Reader, cites []*cite) (bool, error) {
	type want struct {
		c *cite
		i int
	}
	pending := func() []want {
		var out []want
		for _, c := range cites {
			for i, f := range c.found {
				if !f {
					out = append(out, want{c, i})
				}
			}
		}
		return out
	}
	wants := pending()
	keep := 0
	for _, w := range wants {
		keep = max(keep, len(w.c.pieces[w.i])-1)
	}
	look := func(area []byte) error {
		s.work += int64(len(area)) * int64(len(wants))
		if s.work > s.lim.Search {
			return errSearchBound
		}
		for _, w := range wants {
			if !w.c.found[w.i] && bytes.Contains(area, []byte(w.c.pieces[w.i])) {
				w.c.found[w.i] = true
			}
		}
		wants = pending()
		return nil
	}
	br := bufio.NewReaderSize(text, 1<<20)
	in := make([]byte, 1<<20)
	var out []byte
	carry, tail := 0, 0
	space, any := false, false
	for len(wants) > 0 {
		n, err := br.Read(in[carry:])
		b := in[:carry+n]
		carry = 0
		for i := 0; i < len(b); {
			r, size := rune(b[i]), 1
			if r >= utf8.RuneSelf {
				if !utf8.FullRune(b[i:]) && err == nil {
					carry = copy(in, b[i:])
					break
				}
				r, size = utf8.DecodeRune(b[i:])
			}
			if unicode.IsSpace(r) {
				space = space || any
			} else {
				if space {
					out = append(out, ' ')
					space = false
				}
				out, any = append(out, b[i:i+size]...), true
			}
			i += size
		}
		if len(out) > tail {
			if lerr := look(out); lerr != nil {
				return false, lerr
			}
			tail = min(keep, len(out))
			out = append(out[:0], out[len(out)-tail:]...)
		}
		switch {
		case errors.Is(err, io.EOF):
			return true, nil
		case err != nil:
			return false, err
		}
	}
	return false, nil
}

func (s *state) finish(c *cite) {
	if c.done() {
		return
	}
	found := !slices.Contains(c.found, false)
	switch {
	case found:
	case c.searchWhy != "":
		c.set(benchscore.CitationNotChecked, c.searchWhy, 0)
		return
	case s.absentScope(c):
		switch {
		case c.rung != benchscore.CitationUnknown:
			c.set(c.rung, "", 0)
		case c.rungWhy != "":
			c.set(benchscore.CitationNotChecked, c.rungWhy, 0)
		case c.scopeWhy != "":
			c.set(benchscore.CitationNotChecked, c.scopeWhy, 0)
		default:
			c.set(benchscore.CitationAbsent, "", 0)
		}
		return
	}
	switch {
	case found && !c.lined:
		c.set(benchscore.CitationUnlined, "", 0)
	case !c.lined || c.input < 0 && !c.searched:
		c.set(benchscore.CitationNotChecked, WhyNotText, 0)
	case c.input < 0:
		c.set(benchscore.CitationNotChecked, WhyMember, 0)
	case c.tooLarge:
		c.set(benchscore.CitationNotChecked, WhySpan, 0)
	case c.evicted:
		c.set(benchscore.CitationNotChecked, WhyBudget, 0)
	case c.linesWhy != "":
		c.set(benchscore.CitationNotChecked, c.linesWhy, 0)
	case !c.seen:
		c.set(benchscore.CitationNotChecked, WhyPath, 0)
	case !c.textSeen:
		c.set(benchscore.CitationNotChecked, WhyNotText, 0)
	default:
		c.set(benchscore.CitationElsewhere, "", 0)
	}
}

func matches(path string, names []string) bool {
	if path == "" || len(names) == 0 {
		return true
	}
	n, p := normalPath(strings.Join(names, "/")), normalPath(path)
	return p != "" && (n == p || strings.HasSuffix(n, "/"+p))
}

func normalPath(s string) string {
	var out []string
	for _, seg := range strings.FieldsFunc(s, func(r rune) bool { return r == '/' || r == '!' }) {
		if seg = strings.TrimSuffix(seg, ".gz"); seg != "." && seg != "" {
			out = append(out, seg)
		}
	}
	return strings.Join(out, "/")
}

func inputFor(members rcabridge.Members, inputs []Input, member string) (int, bool) {
	one := func() (int, bool) {
		at, n := -1, 0
		for i, in := range inputs {
			if !in.Dependency {
				at, n = i, n+1
			}
		}
		if n != 1 {
			return -1, false
		}
		return at, true
	}
	if member == "" {
		return one()
	}
	m, ok := members.Of(member)
	if !ok {
		return -1, false
	}
	for _, name := range []string{m.Name, m.Label} {
		if i := slices.IndexFunc(inputs, func(in Input) bool { return name != "" && in.Name == name }); i >= 0 {
			return i, true
		}
	}
	if members.Len() == 1 {
		return one()
	}
	return -1, false
}
