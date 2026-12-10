// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

const MaxPerturbationLogBytes = 16 << 20

func PerturbationLogSeal(blob []byte) (string, error) {

	if err := CheckSealable(blob); err != nil {
		return "", fmt.Errorf("the perturbation log: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(blob))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		return "", fmt.Errorf("the perturbation log does not decode: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return "", errors.New("the perturbation log holds more than one JSON value")
	}
	if doc == nil {
		return "", errors.New("the perturbation log is not a JSON object")
	}
	delete(doc, "seal")
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return "", err
	}
	return BytesSHA256(bytes.TrimSuffix(b.Bytes(), []byte("\n"))), nil
}

func CheckSealable(blob []byte) error {
	if !utf8.Valid(blob) {
		return errors.New("not valid UTF-8")
	}
	if !json.Valid(blob) {
		return errors.New("not valid JSON")
	}
	return uniqueMembers(blob)
}

func uniqueMembers(blob []byte) error {
	dec := json.NewDecoder(bytes.NewReader(blob))
	type frame struct {
		names map[string]bool
		key   bool
	}
	var stack []*frame
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("the perturbation log does not decode: %w", err)
		}
		var top *frame
		if len(stack) > 0 {
			top = stack[len(stack)-1]
		}
		if name, isName := tok.(string); isName && top != nil && top.key {
			folded := strings.ToUpper(strings.ToLower(name))
			if top.names[folded] {
				return fmt.Errorf("the perturbation log names member %q twice in one object", name)
			}
			top.names[folded], top.key = true, false
			continue
		}
		switch tok {
		case json.Delim('{'):
			stack = append(stack, &frame{names: map[string]bool{}, key: true})
			continue
		case json.Delim('['):
			stack = append(stack, &frame{})
			continue
		case json.Delim('}'), json.Delim(']'):
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 && stack[len(stack)-1].names != nil {
			stack[len(stack)-1].key = true
		}
	}
}
