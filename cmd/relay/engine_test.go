package main

import (
	"path/filepath"
	"testing"
)

func TestEnginePreference(t *testing.T) {
	path := filepath.Join(t.TempDir(), "engine")
	engine, err := loadEngine(path, "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if name, editable := engine.EngineSettings(); name != "ollama" || !editable {
		t.Fatalf("default engine = %q, editable = %t", name, editable)
	}
	if err := engine.SetEngine("lmstudio"); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetEngine("invalid"); err == nil {
		t.Fatal("accepted invalid engine")
	}
	reloaded, err := loadEngine(path, "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if name, _ := reloaded.EngineSettings(); name != "lmstudio" {
		t.Fatalf("saved engine = %q", name)
	}
	override, err := loadEngine(path, "ollama", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if name, editable := override.EngineSettings(); name != "ollama" || editable {
		t.Fatalf("overridden engine = %q, editable = %t", name, editable)
	}
	if err := override.SetEngine("lmstudio"); err == nil {
		t.Fatal("changed a launch override")
	}
}
