// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"maps"
	"slices"
	"strings"
)

type Surface string

const (
	SurfaceKernelDump      Surface = "kernel_dump"
	SurfaceAndroidLog      Surface = "android_log"
	SurfaceSystemTrace     Surface = "system_trace"
	SurfacePacketCapture   Surface = "packet_capture"
	SurfaceBasebandCapture Surface = "baseband_capture"
	SurfaceVehicleBus      Surface = "vehicle_bus"

	SurfaceTextLog Surface = "text_log"

	SurfaceConfigDocument Surface = "config_document"

	SurfaceDatabaseSnapshot Surface = "database_snapshot"

	SurfaceDLTTrace Surface = "dlt_trace"
)

func BasebandProtocolLayers() []string {
	return []string{"PHY", "MAC", "RLC", "PDCP", "SDAP", "RRC", "RR", "NAS", "IMS"}
}

type CitationKind string

const (
	CitationLineSpan       CitationKind = "line_span"
	CitationRecordIdentity CitationKind = "record_identity"
)

type SurfaceSpec struct {
	Locus []string

	Adjacency string

	AdjacentMay []string

	Citation CitationKind

	Closed map[string][]string

	FoldCase []string

	Canonical []string

	FileLevel string

	FileIsCapture bool

	OwnNamespace map[string][]string

	Nests []string

	PidLevel string

	NamesNext []string

	ReportLevels map[string][]string

	UnreadLevels map[string]string

	StandIn     string
	StandInFrom []string

	FoldsWords []string

	TagPairs bool

	Outside []string

	OutsideInMixedBundle bool
}

func GenericLevels() []string { return []string{MemberLevel, "process", "component", FinerPlaceLevel} }

const (
	unreadMember = "a single capture's place names no file of it; a bundle reads the member as its first coordinate"

	unreadOwnLevels = "the surface's coordinates are the contract's own levels for it, which this generic level does not name"
)

var surfaces = map[Surface]SurfaceSpec{
	SurfaceKernelDump: {
		Locus:       []string{"subsystem", "file", "function"},
		FileLevel:   "file",
		Adjacency:   "direct caller or callee of the keyed function, or another file on the keyed subsystem's call path",
		AdjacentMay: []string{"file", "function"},
		Citation:    CitationLineSpan,

		ReportLevels: map[string][]string{"subsystem": {"subsystem", "component"}},
		UnreadLevels: map[string]string{MemberLevel: unreadMember, "process": "a kernel report's process is a task (swapper/4, kworker), which is no level here"},
		FoldsWords:   []string{"subsystem"},
	},
	SurfaceAndroidLog: {
		Locus:        []string{"process", "package", "component"},
		Adjacency:    "the counterpart of a cross-process call: the system service a component called, or the caller of a service that failed",
		AdjacentMay:  []string{"process", "package", "component"},
		Citation:     CitationLineSpan,
		OwnNamespace: map[string][]string{"component": everyQualifier()},
		Nests:        []string{"package"},
		PidLevel:     "process",
		NamesNext:    []string{"process"},
		UnreadLevels: map[string]string{MemberLevel: unreadMember,
			FinerPlaceLevel: "a method is finer than the component, the surface's finest level"},

		StandIn:  FinerPlaceLevel,
		TagPairs: true,
		Outside:  []string{EndpointLevel},
	},
	SurfaceSystemTrace: {
		Locus:        []string{"process", "thread", "behaviour"},
		Adjacency:    "another thread in the keyed process, or the thread on the other side of the keyed lock or dependency",
		AdjacentMay:  []string{"process", "thread", "behaviour"},
		Citation:     CitationRecordIdentity,
		OwnNamespace: map[string][]string{"behaviour": {".", "#", "::"}},
		PidLevel:     "process",
		ReportLevels: map[string][]string{"behaviour": {"behaviour", "function", "component"}},
		UnreadLevels: map[string]string{MemberLevel: unreadMember},
	},
	SurfacePacketCapture: {
		Locus:                []string{EndpointLevel, "protocol", "flow"},
		Adjacency:            "the peer endpoint, or the flow enclosing the keyed one",
		AdjacentMay:          []string{EndpointLevel, "flow"},
		Citation:             CitationRecordIdentity,
		FoldCase:             []string{EndpointLevel, "protocol"},
		OutsideInMixedBundle: true,
		UnreadLevels: map[string]string{MemberLevel: unreadMember, "process": unreadOwnLevels, "component": unreadOwnLevels,
			FinerPlaceLevel: unreadOwnLevels},
	},
	SurfaceBasebandCapture: {
		Locus:        []string{"protocol_layer", "procedure", "cause_code"},
		Adjacency:    "the adjacent protocol layer, or another procedure in the same session",
		AdjacentMay:  []string{"protocol_layer", "procedure", "cause_code"},
		Citation:     CitationRecordIdentity,
		Closed:       map[string][]string{"protocol_layer": BasebandProtocolLayers()},
		Canonical:    []string{"cause_code"},
		ReportLevels: map[string][]string{"procedure": {"procedure", "component", "function"}},
		UnreadLevels: map[string]string{MemberLevel: unreadMember, "process": "a modem's firmware runs no process a capture names"},
	},
	SurfaceVehicleBus: {
		Locus:        []string{"bus", "node", "message", "signal"},
		Adjacency:    "another message the keyed node sends, another signal of the keyed message, or the node that consumes the keyed signal",
		AdjacentMay:  []string{"node", "message", "signal"},
		Citation:     CitationRecordIdentity,
		OwnNamespace: map[string][]string{"signal": everyQualifier()},
		UnreadLevels: map[string]string{MemberLevel: unreadMember, "process": unreadOwnLevels, "component": unreadOwnLevels,
			FinerPlaceLevel: unreadOwnLevels},
	},
	SurfaceTextLog: {
		Locus:         []string{"source", "component", "event"},
		FileLevel:     "source",
		FileIsCapture: true,
		Adjacency:     "another event from the keyed component, or the component the keyed event names",
		AdjacentMay:   []string{"component", "event"},
		Citation:      CitationLineSpan,

		ReportLevels: map[string][]string{
			"source":    {"source", "member"},
			"component": {"process", "component"},
			"event":     {"event", "component", "function"},
		},

		StandIn:     FinerPlaceLevel,
		StandInFrom: []string{"component"},
	},
	SurfaceConfigDocument: {
		Locus:       []string{"document", "section", "setting"},
		FileLevel:   "document",
		Adjacency:   "another setting in the keyed section, or the same setting in another document",
		AdjacentMay: []string{"document", "setting"},
		Citation:    CitationLineSpan,
		UnreadLevels: map[string]string{
			MemberLevel: "a configuration capture holds several documents, so the capture is not the document level",
			"process":   unreadOwnLevels, "component": unreadOwnLevels, FinerPlaceLevel: unreadOwnLevels},
	},

	SurfaceDatabaseSnapshot: {
		Locus:         []string{"database", "table", "row"},
		FileLevel:     "database",
		FileIsCapture: true,
		Adjacency:     "another row of the keyed table, or the row of another table that references the keyed row or that it references",
		AdjacentMay:   []string{"table", "row"},
		Citation:      CitationRecordIdentity,
		FoldCase:      []string{"table"},
		ReportLevels:  map[string][]string{"database": {"database", "member"}},
		UnreadLevels:  map[string]string{"process": unreadOwnLevels, "component": unreadOwnLevels, FinerPlaceLevel: unreadOwnLevels},
	},

	SurfaceDLTTrace: {
		Locus:       []string{"ecu", "application", "context"},
		Adjacency:   "another context of the keyed application, or the application on the other side of the keyed service",
		AdjacentMay: []string{"ecu", "application", "context"},
		Citation:    CitationRecordIdentity,
		UnreadLevels: map[string]string{MemberLevel: unreadMember, "process": unreadOwnLevels, "component": unreadOwnLevels,
			FinerPlaceLevel: unreadOwnLevels},
	},
}

const LocusRevision = 1

type supersededLayout struct {
	until       int
	locus       []string
	adjacency   string
	adjacentMay []string
}

var supersededLayouts = map[Surface][]supersededLayout{
	SurfaceVehicleBus: {{
		until:       1,
		locus:       []string{"bus", "node", "signal"},
		adjacency:   "another signal from the keyed node, or the node that consumes the keyed signal",
		adjacentMay: []string{"node", "signal"},
	}},
}

func specAt(s Surface, rev int) (SurfaceSpec, bool) {
	spec, ok := surfaces[s]
	for _, l := range supersededLayouts[s] {
		if rev < l.until {
			spec.Locus, spec.Adjacency, spec.AdjacentMay = l.locus, l.adjacency, l.adjacentMay
			break
		}
	}
	return spec, ok
}

func WrittenRevision(sh Shape) int {
	rev := 0
	for _, s := range sh.surfacesOf() {
		for _, l := range supersededLayouts[s] {
			rev = max(rev, l.until)
		}
	}
	return rev
}

func sameLayouts(a, b Key) bool {
	return !slices.ContainsFunc(a.Shape().surfacesOf(), func(s Surface) bool {
		return !slices.Equal(a.Shape().spec(s).Locus, b.Shape().spec(s).Locus)
	})
}

func Surfaces() []Surface {
	return slices.Sorted(maps.Keys(surfaces))
}

func SpecFor(s Surface) (SurfaceSpec, bool) { return SpecAt(s, LocusRevision) }

func SpecAt(s Surface, rev int) (SurfaceSpec, bool) {
	spec, ok := specAt(s, rev)
	if !ok {
		return SurfaceSpec{}, false
	}
	spec.Locus = slices.Clone(spec.Locus)
	spec.AdjacentMay = slices.Clone(spec.AdjacentMay)
	spec.FoldCase = slices.Clone(spec.FoldCase)
	spec.Canonical = slices.Clone(spec.Canonical)
	spec.OwnNamespace = cloneLists(spec.OwnNamespace)
	spec.Nests = slices.Clone(spec.Nests)
	spec.NamesNext = slices.Clone(spec.NamesNext)
	spec.Closed = cloneLists(spec.Closed)
	spec.ReportLevels = cloneLists(spec.ReportLevels)
	spec.StandInFrom = slices.Clone(spec.StandInFrom)
	spec.FoldsWords = slices.Clone(spec.FoldsWords)
	spec.Outside = slices.Clone(spec.Outside)
	return spec, true
}

func cloneLists(m map[string][]string) map[string][]string {
	if m == nil {
		return nil
	}
	out := make(map[string][]string, len(m))
	for k, v := range m {
		out[k] = slices.Clone(v)
	}
	return out
}

func everyQualifier() []string {
	return strings.Split(qualifiers, "")
}

func ValidSurface(s Surface) bool {
	_, ok := surfaces[s]
	return ok
}
