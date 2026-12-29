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
		{"homeprod", "arch", []string{"Preparar VPS", "Swap", "Configurar Obsidian Sync"}},
		{"homeprod", "ubuntu", []string{"Swap"}},
		{"homelab", "ubuntu", []string{"DNS", "Swap", "CasaOS"}},
		{"desktop", "cachyos", nil},
	} {
		t.Run(tt.host+"/"+tt.osID, func(t *testing.T) {
			m := openMenu(t, newMenuForOS(tt.host, tt.osID), screenSystem)
			if _, found := findMenuLink(m, screenServer); found != (len(tt.want) > 0) {
				t.Fatalf("acesso ao menu Servidor incorreto: %v", m.items())
			}
			if len(tt.want) == 0 {
				return
			}
			m = openMenu(t, m, screenServer)
			if got := menuTitles(m.items()); !slices.Equal(got, tt.want) {
				t.Fatalf("opções do Servidor: %v, esperava %v", got, tt.want)
			}
			m = openMenu(t, m, screenSwap)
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
	if err := configureVPSSwap(&c, "arch", "homeprod"); !errors.Is(err, errActionCanceled) {
		t.Fatalf("cancelamento: %v", err)
	}
	if !strings.Contains(output.String(), vpsSwapPath("homeprod")) || !strings.Contains(output.String(), "Não configura hibernação") {
		t.Fatalf("plano de swap não exibido: %s", &output)
	}
}
