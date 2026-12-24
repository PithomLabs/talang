package token

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"time"
)

// maxCanonicalDepth bounds the canonical encoder so hostile inputs cannot
// exhaust the stack. The safe evaluator enforces much smaller depths; this
// is a backstop for direct users of this package.
const maxCanonicalDepth = 10000

// CanonicalJSON renders a token in a deterministic byte form: struct keys
// are fixed, map keys are sorted, and times are normalized to UTC
// RFC3339Nano. Two parses of the same expression text always produce
// identical bytes. Numeric spelling is part of identity: 1.0 and 1 are
// different rule texts and digest differently.
func CanonicalJSON(t *TaToken) ([]byte, error) {
	v, err := canonicalValue(t, 0)
	if err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

// Digest returns the hex SHA-256 of the canonical form. It identifies the
// exact evaluated artifact: identical text and encoder version always
// produce the identical digest.
func Digest(t *TaToken) (string, error) {
	c, err := CanonicalJSON(t)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(c)
	return hex.EncodeToString(sum[:]), nil
}

func canonicalValue(t *TaToken, depth int) (interface{}, error) {
	if t == nil {
		return map[string]interface{}{"kind": "null"}, nil
	}
	if depth > maxCanonicalDepth {
		return nil, errors.New("token exceeds maximum canonical depth")
	}
	switch t.Kind {
	case Decimal:
		return map[string]interface{}{"kind": "decimal", "value": t.Decimal.String()}, nil
	case String:
		return map[string]interface{}{"kind": "string", "value": t.String}, nil
	case Boolean:
		return map[string]interface{}{"kind": "boolean", "value": t.Bool}, nil
	case Time:
		return map[string]interface{}{"kind": "time", "value": t.Time.UTC().Format(time.RFC3339Nano)}, nil
	case Null:
		return map[string]interface{}{"kind": "null"}, nil
	case Missing:
		return map[string]interface{}{"kind": "missing", "reason": t.MissingReason}, nil
	case List:
		items := make([]interface{}, len(t.Children))
		for i, child := range t.Children {
			v, err := canonicalValue(child, depth+1)
			if err != nil {
				return nil, err
			}
			items[i] = v
		}
		return map[string]interface{}{"kind": "list", "items": items}, nil
	case Map:
		keys := make([]string, len(t.Keys))
		copy(keys, t.Keys)
		sort.Strings(keys)
		entries := make([]interface{}, 0, len(keys))
		for _, key := range keys {
			v, err := canonicalValue(t.MapItem(key), depth+1)
			if err != nil {
				return nil, err
			}
			entries = append(entries, map[string]interface{}{"key": key, "value": v})
		}
		return map[string]interface{}{"kind": "map", "entries": entries}, nil
	case Token:
		children := make([]interface{}, len(t.Children))
		for i, child := range t.Children {
			v, err := canonicalValue(child, depth+1)
			if err != nil {
				return nil, err
			}
			children[i] = v
		}
		return map[string]interface{}{"kind": "token", "name": t.String, "children": children}, nil
	default:
		return map[string]interface{}{"kind": "unknown"}, nil
	}
}
