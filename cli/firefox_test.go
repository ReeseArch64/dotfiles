package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFirefoxDefaultCheckFollowsLinkHandler(t *testing.T) {
	for _, tt := range []struct {
		name, handler, existing string
		want                    map[string]any
	}{
		{name: "firefox recebe os links", handler: "firefox.desktop\n"},
		{name: "omarchy sem políticas", handler: "omarchy-browser.desktop\n", want: map[string]any{"DontCheckDefaultBrowser": true}},
		{name: "omarchy preserva políticas", handler: "omarchy-browser.desktop\n", existing: `{"policies":{"DisableTelemetry":true}}`,
			want: map[string]any{"DisableTelemetry": true, "DontCheckDefaultBrowser": true}},
		{name: "política já aplicada", handler: "omarchy-browser.desktop\n", existing: `{"policies":{"DontCheckDefaultBrowser":true}}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			policy := filepath.Join(t.TempDir(), "policies", "policies.json")
			if tt.existing != "" {
				sdkTestFile(t, policy, tt.existing)
			}
			previous := firefoxPolicyFile
			firefoxPolicyFile = policy
			t.Cleanup(func() { firefoxPolicyFile = previous })
			var calls []string
			commands := sshCommands{
				capture: func(_ string, argv ...string) (string, error) {
					if !slices.Equal(argv, []string{"xdg-mime", "query", "default", "x-scheme-handler/https"}) {
						t.Fatalf("consulta inesperada: %v", argv)
					}
					return tt.handler, nil
				},
				interactive: func(argv ...string) error {
					calls = append(calls, strings.Join(argv, " "))
					if argv[0] == "sudo" {
						data, err := os.ReadFile(argv[len(argv)-2])
						if err != nil {
							return err
						}
						var document map[string]map[string]any
						if err := json.Unmarshal(data, &document); err != nil || !mapsEqual(document["policies"], tt.want) {
							t.Fatalf("políticas gravadas: %s, %v", data, err)
						}
					}
					return nil
				},
			}
			if err := setFirefoxDefault(commands, io.Discard); err != nil {
				t.Fatal(err)
			}
			want := []string{"env -u BROWSER XDG_CURRENT_DESKTOP= xdg-settings set default-web-browser firefox.desktop"}
			if tt.want != nil {
				want = append(want, "sudo install -D -m 0644 -- "+strings.TrimPrefix(calls[len(calls)-1], "sudo install -D -m 0644 -- "))
				if !strings.HasSuffix(calls[len(calls)-1], " "+policy) {
					t.Fatalf("destino da política: %v", calls)
				}
			}
			if !slices.Equal(calls, want) {
				t.Fatalf("comandos: %v", calls)
			}
		})
	}
}

func mapsEqual(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if b[key] != value {
			return false
		}
	}
	return true
}
