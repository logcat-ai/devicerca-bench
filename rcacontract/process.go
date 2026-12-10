package rcacontract

import (
	"strconv"
	"strings"
)

// processLevel is the locus level whose value FormatProcess writes.
const processLevel = "process"

// maxPIDDigits bounds the number a process value carries.
const maxPIDDigits = 7

// FormatProcess is the process level's value: "name (pid N)", "pid N" where no
// name is known (a bare number reads as a name), or the name alone where no
// number is.
func FormatProcess(name string, pid int) string {
	switch {
	case name != "" && pid > 0:
		return name + " (pid " + strconv.Itoa(pid) + ")"
	case pid > 0:
		return "pid " + strconv.Itoa(pid)
	default:
		return name
	}
}

// ParseProcess reads a value FormatProcess wrote with a number: "<name> (pid
// <N>)" or "pid <N>". ok is false for any other spelling, a name alone
// included; pid is the number as written.
func ParseProcess(v string) (name, pid string, ok bool) {
	if n, found := strings.CutPrefix(v, "pid "); found {
		if !digits(n) || len(n) > maxPIDDigits {
			return "", "", false
		}
		return "", n, true
	}
	rest, found := strings.CutSuffix(v, ")")
	if !found {
		return "", "", false
	}
	i := strings.LastIndex(rest, " (pid ")
	if i <= 0 || rest[i-1] == ' ' {
		return "", "", false
	}
	name, pid = rest[:i], rest[i+len(" (pid "):]
	if !digits(pid) || len(pid) > maxPIDDigits || digits(name) {
		return "", "", false
	}
	return name, pid, true
}

// Process is a process-level step's value as ParseProcess reads it; ok is
// false at any other level.
func (s LocusStep) Process() (name, pid string, ok bool) {
	if s.Level.String() != processLevel {
		return "", "", false
	}
	return ParseProcess(s.Value)
}

// digits reports a non-empty run of decimal digits.
func digits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
