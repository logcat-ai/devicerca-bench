// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

var (
	captureFormats = []string{".pcap", ".pcapng", ".dlt", ".db", ".sqlite", ".sqlite3", ".asc", ".blf", ".trc", ".log", ".txt",
		".zip", ".perfetto-trace", ".pftrace"}
	captureCompressions = []string{".gz", ".xz", ".zst", ".bz2"}
)

func CaptureFormats() []string { return slices.Clone(captureFormats) }

func CaptureFormatExt(name string) (string, bool) {
	base := strings.ToLower(filepath.Base(name))
	ext := filepath.Ext(base)
	if IsCaptureCompression(ext) {
		ext = filepath.Ext(strings.TrimSuffix(base, ext))
	}
	if slices.Contains(captureFormats, ext) {
		return ext, true
	}
	return "", false
}

func CaptureExtension(name string) (string, error) {
	if fmtExt, ok := CaptureFormatExt(name); ok {
		base := strings.ToLower(filepath.Base(name))
		ext := filepath.Ext(base)
		if IsCaptureCompression(ext) {
			return fmtExt + ext, nil
		}
		return fmtExt, nil
	}
	return "", Refused(fmt.Errorf("capture %s is not named for a format a generated capture is staged as (%s, optionally under %s)",
		filepath.Base(name), strings.Join(CaptureFormats(), " "), strings.Join(captureCompressions, " ")))
}

func IsCaptureCompression(ext string) bool { return slices.Contains(captureCompressions, ext) }
