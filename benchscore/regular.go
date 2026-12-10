// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"path/filepath"
)

func RegularFileSHA256(path string) (string, error) {
	f, err := OpenRegular(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sum, _, err := SHA256Limited(f, path, math.MaxInt64)
	return sum, err
}

func ReadRegularFileLimited(path string, limit int64) ([]byte, error) {
	f, err := OpenRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadLimited(f, filepath.Base(path), limit)
}

func SHA256Limited(r io.Reader, name string, limit int64) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, limit))
	if err != nil {
		return "", n, err
	}
	var one [1]byte
	switch _, err := io.ReadFull(r, one[:]); {
	case err == nil:
		return "", n, fmt.Errorf("%s is over %d bytes: %w", name, limit, ErrOverLimit)
	case err != io.EOF:
		return "", n, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
