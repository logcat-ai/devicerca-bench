package rcacontract

// AllLevels returns every conformance level above LevelNone in ascending order.
func AllLevels() []Level { return []Level{LevelAnswer, LevelEvidenced, LevelInvestigated} }

// levels1 is Level's words and meanings at 1.0.0, where Level 3 requires tests only for cause and
// candidates conclusions (non-cause conclusions qualify without an empty tests array).
var levels1 = vocab{kind: "level", terms: replacingTerm(levels07.terms, "investigated",
	term{"investigated", "also states the tests run against the candidate causes and the verdict each gave when concluding a cause or candidates"})}

// Describe1 is the level in a reader's words at 1.0.0.
func (l Level) Describe1() string { return levels1.describe(uint8(l)) }

// Level1 is the highest RCAfile 1.x conformance level d meets. Compared to 0.7.x (Document07.Level),
// Level 3 requires tests only when conclusion.state is cause or candidates; non-cause reports
// (no_fault, undetermined, none) qualify for Level 3 without stating an empty tests array.
func Level1(d Document07) Level { return levelOf(d.missesWith(false)) }

// Lacks1 is what d is missing to meet l under RCAfile 1.x rules, lower levels first.
func Lacks1(d Document07, l Level) []Lack { return lacksOf(d.missesWith(false), l, propertyType07) }
