package main

import (
	"os"
	"strings"
	"testing"
)

func TestPiToolsAreInMiseConfig(t *testing.T) {
	data, err := os.ReadFile("../cachyos/mise/mise.toml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"pi", "bun", "node", piTgrepTool} {
		key := tool
		if strings.Contains(tool, ":") {
			key = `"` + tool + `"`
		}
		if !strings.Contains(string(data), "\n"+key+" = ") {
			t.Fatalf("%s ausente do mise.toml", tool)
		}
	}
}
