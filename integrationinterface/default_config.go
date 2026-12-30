package integrationinterface

import (
	"encoding/json"
	"reflect"
)

// DefaultConfigRef pairs an integration name with the defaults it contributes
// to the open-chat server configuration document.
type DefaultConfigRef struct {
	IntegrationName string
	DefaultConfig   map[string]interface{}
}

// DefaultConfigContributions returns the ExtendDefaultConfig maps declared by
// registered integrations, in integration-name order. Integrations without a
// default config are omitted.
func DefaultConfigContributions() []DefaultConfigRef {
	defs := List()
	out := make([]DefaultConfigRef, 0, len(defs))
	for _, def := range defs {
		if len(def.ExtendDefaultConfig) == 0 {
			continue
		}
		out = append(out, DefaultConfigRef{
			IntegrationName: def.Name,
			DefaultConfig:   cloneJSONMap(def.ExtendDefaultConfig),
		})
	}
	return out
}

// ApplyDefaultConfig merges every registered integration's ExtendDefaultConfig
// into current. Explicit values in current win over defaults. Nested maps are
// merged recursively; list values are concatenated (preserving current order
// first) with duplicate scalar/object entries removed so multiple integrations
// can extend one list such as bootstrap.cross_context.sources.
func ApplyDefaultConfig(current map[string]interface{}) map[string]interface{} {
	out := cloneJSONMap(current)
	if out == nil {
		out = map[string]interface{}{}
	}
	for _, def := range List() {
		if len(def.ExtendDefaultConfig) == 0 {
			continue
		}
		out = mergeDefaultJSONMaps(out, cloneJSONMap(def.ExtendDefaultConfig))
	}
	return out
}

// CrossContextDevelopmentConfig builds the standard ExtendDefaultConfig entry
// through which an integration registers its own DEVELOPMENT.md with the
// cross_context integration. The source path is relative to the open-chat
// repository root; the generated context is appended to DEVELOPMENT.md,
// AGENTS.md and CLAUDE.md.
func CrossContextDevelopmentConfig(source string) map[string]interface{} {
	return map[string]interface{}{
		"bootstrap": map[string]interface{}{
			"cross_context": map[string]interface{}{
				"sources": []interface{}{
					map[string]interface{}{
						"source": source,
						"mode":   "append",
						"dest":   []interface{}{"./DEVELOPMENT.md", "./AGENTS.md", "./CLAUDE.md"},
					},
				},
			},
		},
	}
}

func mergeDefaultJSONMaps(current, defaults map[string]interface{}) map[string]interface{} {
	if current == nil {
		current = map[string]interface{}{}
	}
	if defaults == nil {
		return current
	}
	out := cloneJSONMap(current)
	for key, rawDefault := range defaults {
		existing, exists := out[key]
		if !exists || existing == nil {
			out[key] = cloneJSONValue(rawDefault)
			continue
		}
		existingMap, existingIsMap := existing.(map[string]interface{})
		defaultMap, defaultIsMap := rawDefault.(map[string]interface{})
		if existingIsMap && defaultIsMap {
			out[key] = mergeDefaultJSONMaps(existingMap, defaultMap)
			continue
		}
		existingList, existingIsList := asInterfaceSlice(existing)
		defaultList, defaultIsList := asInterfaceSlice(rawDefault)
		if existingIsList && defaultIsList {
			out[key] = appendUniqueJSONValues(existingList, defaultList)
		}
		// Scalar / mismatched types: explicit user configuration wins.
	}
	return out
}

func asInterfaceSlice(value interface{}) ([]interface{}, bool) {
	switch typed := value.(type) {
	case []interface{}:
		return typed, true
	case []string:
		out := make([]interface{}, len(typed))
		for i, item := range typed {
			out[i] = item
		}
		return out, true
	default:
		return nil, false
	}
}

func appendUniqueJSONValues(existing, extra []interface{}) []interface{} {
	out := make([]interface{}, 0, len(existing)+len(extra))
	for _, item := range existing {
		out = append(out, cloneJSONValue(item))
	}
	for _, candidate := range extra {
		duplicate := false
		for _, present := range out {
			if reflect.DeepEqual(jsonComparable(present), jsonComparable(candidate)) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			out = append(out, cloneJSONValue(candidate))
		}
	}
	return out
}

func jsonComparable(value interface{}) interface{} {
	raw, err := json.Marshal(value)
	if err != nil {
		return value
	}
	var normalized interface{}
	if err := json.Unmarshal(raw, &normalized); err != nil {
		return value
	}
	return normalized
}
