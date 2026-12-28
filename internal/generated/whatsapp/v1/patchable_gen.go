// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:04e8b430ab2dfc8a9a928cb72a032fd35b1d88ce28a84101ed103e59aabb75fc.
package whatsappv1

import "encoding/json"

// Patchable tracks whether a request-body field is present. With the
// field's omitzero tag an absent value (Present false) is omitted; a present
// value encodes Value, so Patchable[*T] with a nil Value sends null (clear).
type Patchable[T any] struct {
	Value   T
	Present bool
}

// IsZero reports whether the field is absent.
func (p Patchable[T]) IsZero() bool {
	return !p.Present
}

// MarshalJSON encodes Value, or null when absent.
func (p Patchable[T]) MarshalJSON() ([]byte, error) {
	if !p.Present {
		return []byte("null"), nil
	}
	return json.Marshal(p.Value)
}

// UnmarshalJSON marks the field present and decodes Value.
func (p *Patchable[T]) UnmarshalJSON(data []byte) error {
	p.Present = true
	return json.Unmarshal(data, &p.Value)
}
