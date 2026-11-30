package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// KeyRequirement requires every allOf key and, when anyOf is present, at
// least one anyOf key. Each group is sorted and deduplicated. The zero value
// requires no keys and encodes as {"allOf":[]}.
type KeyRequirement struct {
	all []string
	any []string
}

// keyPattern is the permission key grammar
// (<service>.<resource>.<action>, lowercase snake case).
var keyPattern = regexp.MustCompile(`^[a-z]+(_[a-z]+)*\.[a-z]+(_[a-z]+)*\.[a-z]+(_[a-z]+)*$`)

// AllOf returns the requirement that every key is held.
func AllOf(keys ...string) (KeyRequirement, error) {
	if err := checkKeys(keys); err != nil {
		return KeyRequirement{}, err
	}
	return KeyRequirement{all: normalizeKeys(keys)}, nil
}

// AnyOf returns the requirement that at least one of two or more distinct
// keys is held.
func AnyOf(keys ...string) (KeyRequirement, error) {
	normalized := normalizeKeys(keys)
	if len(normalized) < 2 {
		return KeyRequirement{}, errors.New("contracts: anyOf needs at least two distinct keys")
	}
	if err := checkKeys(normalized); err != nil {
		return KeyRequirement{}, err
	}
	return KeyRequirement{any: normalized}, nil
}

func checkKeys(keys []string) error {
	for _, key := range keys {
		if !keyPattern.MatchString(key) {
			return fmt.Errorf("contracts: malformed permission key %q", key)
		}
	}
	return nil
}

func normalizeKeys(keys []string) []string {
	if len(keys) == 0 {
		return nil
	}
	out := slices.Clone(keys)
	slices.Sort(out)
	return slices.Compact(out)
}

// All returns the keys that must all be held.
func (r KeyRequirement) All() []string { return slices.Clone(r.all) }

// Any returns the alternative keys, at least one of which must be held when present.
func (r KeyRequirement) Any() []string { return slices.Clone(r.any) }

// Keys returns every key the requirement names, sorted.
func (r KeyRequirement) Keys() []string {
	keys := append(r.All(), r.any...)
	slices.Sort(keys)
	return keys
}

// SatisfiedBy reports whether has identifies enough held keys.
func (r KeyRequirement) SatisfiedBy(has func(string) bool) bool {
	for _, key := range r.all {
		if !has(key) {
			return false
		}
	}
	return len(r.any) == 0 || slices.ContainsFunc(r.any, has)
}

// MarshalJSON encodes the closed object.
func (r KeyRequirement) MarshalJSON() ([]byte, error) {
	var wire struct {
		AllOf *[]string `json:"allOf,omitempty"`
		AnyOf []string  `json:"anyOf,omitempty"`
	}
	if len(r.all) > 0 || len(r.any) == 0 {
		all := r.all
		if all == nil {
			all = []string{}
		}
		wire.AllOf = &all
	}
	wire.AnyOf = r.any
	return json.Marshal(wire)
}

// UnmarshalJSON decodes and validates the closed object.
func (r *KeyRequirement) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	open, err := dec.Token()
	if err != nil || open != json.Delim('{') {
		return errors.New("contracts: permission requirement must be an object")
	}
	var all, any []string
	for dec.More() {
		member, err := dec.Token()
		if err != nil {
			return err
		}
		var keys *[]string
		switch member {
		case "allOf":
			keys = &all
		case "anyOf":
			keys = &any
		default:
			return fmt.Errorf("contracts: unknown permission requirement member %q", member)
		}
		if *keys != nil {
			return fmt.Errorf("contracts: duplicate permission requirement member %q", member)
		}
		if err := dec.Decode(keys); err != nil {
			return fmt.Errorf("contracts: permission requirement: %w", err)
		}
		if *keys == nil {
			return fmt.Errorf("contracts: permission requirement member %q must be an array", member)
		}
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	if all == nil && any == nil {
		return errors.New("contracts: permission requirement needs allOf or anyOf")
	}
	req, err := AllOf(all...)
	if err != nil {
		return err
	}
	if any != nil {
		if all != nil && len(req.all) == 0 {
			return errors.New("contracts: allOf must be nonempty when combined with anyOf")
		}
		alternatives, err := AnyOf(any...)
		if err != nil {
			return err
		}
		for _, key := range alternatives.any {
			if _, found := slices.BinarySearch(req.all, key); found {
				return fmt.Errorf("contracts: permission key %q appears in both allOf and anyOf", key)
			}
		}
		req.any = alternatives.any
	}
	*r = req
	return nil
}
