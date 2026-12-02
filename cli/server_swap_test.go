package main

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestServerMenuSwapAvailability(t *testing.T) {
	for _, tt := range []struct {
		host, osID string
		want       []string
	}{
		{"homeprod", "arch", []string{"Preparar VPS", "Swap"}},
		{"homeprod", "ubuntu", []string{"Swap"}},
		{"homelab", "ubuntu", []string{"DNS", "Swap", "CasaOS"}},
		{"desktop", "cachyos", nil},
	} {
		t.Run(tt.host+"/"+tt.osID, func(t *testing.T) {
			m := newMenuForOS(tt.host, tt.osID)
			next, _ := m.handleKey("1")
			m = next.(model)
			next, _ = m.handleKey("5")
			m = next.(model)
			if (m.screen == screenServer) != (len(tt.want) > 0) {
				t.Fatalf("acesso ao menu Servidor incorreto: %s", screenTitle(m.screen))
			}
			m.screen = screenServer
			items := m.items()
			if got := menuTitles(items); !slices.Equal(got, []string{"Preparar VPS", "DNS", "Swap", "CasaOS"}) {
				t.Fatalf("opções do Servidor: %v", got)
			}
			var enabled []string
			for _, item := range items {
				if !item.disabled {
					enabled = append(enabled, item.title)
				}
			}
			if !slices.Equal(enabled, tt.want) {
				t.Fatalf("opções habilitadas: %v, esperava %v", enabled, tt.want)
			}
			if len(enabled) == 0 {
				return
			}
			next, _ = m.handleKey("3")
			m = next.(model)
			item := m.items()[0]
			args := actionArgs(m.profile.menuAction(item.action))
			if m.screen != screenSwap || item.disabled || !slices.Equal(args, []string{"--" + tt.host, "swap"}) || consoleActionForArgs(args) == nil {
				t.Fatalf("rota de swap incorreta: %v, %v", item, args)
			}
		})
	}
}

func TestHomeProdSwapSize(t *testing.T) {
	for _, tt := range []struct {
		memory uint64
		want   int64
	}{
		{1, 1},
		{4 * gibibyte, 1},
		{4*gibibyte + 1, 2},
		{24*gibibyte - 256*(1<<20), 6},
		{24 * gibibyte, 6},
		{32 * gibibyte, 8},
		{64 * gibibyte, 8},
	} {
		got, err := homeProdSwapSize(tt.memory)
		if err != nil || got != tt.want*gibibyte {
			t.Errorf("RAM %d bytes: swap = %d bytes, erro %v; esperava %d GiB", tt.memory, got, err, tt.want)
		}
	}
	if _, err := homeProdSwapSize(0); err == nil {
		t.Fatal("RAM desconhecida não deve criar swap")
	}
}

func TestHomeProdSwapConfirmationBeforeChanges(t *testing.T) {
	var output bytes.Buffer
	c := sshConsole{
		output: &output,
		ask: func(kind promptKind, _ string) (string, error) {
			return "", errActionCanceled
		},
	}
	if err := configureHomeProdSwap(&c, "arch"); !errors.Is(err, errActionCanceled) {
		t.Fatalf("cancelamento: %v", err)
	}
	if !strings.Contains(output.String(), homeProdSwapPath) || !strings.Contains(output.String(), "Não configura hibernação") {
		t.Fatalf("plano de swap não exibido: %s", &output)
	}
}
