package integrationinterface

import (
	"strings"
	"testing"
)

func TestApplyDefaultConfigMergesMapsAndAppendsLists(t *testing.T) {
	name := uniqueName("defaultcfg")
	if err := Register(Definition{
		Name: name,
		ExtendDefaultConfig: map[string]interface{}{
			"bootstrap": map[string]interface{}{
				"cross_context": map[string]interface{}{
					"sources": []interface{}{
						map[string]interface{}{"source": "./clients/integrations/demo/DEVELOPMENT.md", "mode": "append", "dest": []interface{}{"./AGENTS.md"}},
					},
				},
			},
			"env": map[string]interface{}{"DEFAULT_ONLY": "yes", "SHARED": "default"},
		},
	}); err != nil {
		t.Fatalf("register: %v", err)
	}

	current := map[string]interface{}{
		"bootstrap": map[string]interface{}{
			"cross_context": map[string]interface{}{
				"sources": []interface{}{
					map[string]interface{}{"source": "./DEVELOPMENT.md", "mode": "append", "dest": []interface{}{"./AGENTS.md", "./CLAUDE.md"}},
				},
			},
		},
		"env": map[string]interface{}{"SHARED": "user"},
	}
	merged := ApplyDefaultConfig(current)

	env := merged["env"].(map[string]interface{})
	if env["DEFAULT_ONLY"] != "yes" || env["SHARED"] != "user" {
		t.Fatalf("default merge did not preserve user value / add missing default: %#v", env)
	}
	bootstrap := merged["bootstrap"].(map[string]interface{})
	cross := bootstrap["cross_context"].(map[string]interface{})
	sources := cross["sources"].([]interface{})
	if len(sources) != 2 {
		t.Fatalf("expected both sources, got %#v", sources)
	}
	if !strings.Contains(sources[1].(map[string]interface{})["source"].(string), "demo/DEVELOPMENT.md") {
		t.Fatalf("integration source missing: %#v", sources)
	}
	// Applying again must be idempotent (dedupe list entries).
	again := ApplyDefaultConfig(merged)
	againSources := again["bootstrap"].(map[string]interface{})["cross_context"].(map[string]interface{})["sources"].([]interface{})
	if len(againSources) != 2 {
		t.Fatalf("default config merge is not idempotent: %#v", againSources)
	}
}

func TestCrossContextDevelopmentConfigShape(t *testing.T) {
	cfg := CrossContextDevelopmentConfig("./clients/integrations/demo/DEVELOPMENT.md")
	bootstrap := cfg["bootstrap"].(map[string]interface{})
	sources := bootstrap["cross_context"].(map[string]interface{})["sources"].([]interface{})
	if len(sources) != 1 {
		t.Fatalf("expected one source, got %#v", sources)
	}
	source := sources[0].(map[string]interface{})
	if source["source"] != "./clients/integrations/demo/DEVELOPMENT.md" || source["mode"] != "append" {
		t.Fatalf("unexpected source: %#v", source)
	}
	dest := source["dest"].([]interface{})
	if len(dest) != 3 || dest[0] != "./DEVELOPMENT.md" || dest[1] != "./AGENTS.md" || dest[2] != "./CLAUDE.md" {
		t.Fatalf("unexpected dest: %#v", dest)
	}
}
