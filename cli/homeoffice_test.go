package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestHomeOfficeOffersOnlyTheBasics(t *testing.T) {
	var names []string
	for _, command := range newMenuForOS("homeoffice-alan", "arch").directCommands() {
		names = append(names, command.name)
	}
	slices.Sort(names)
	want := []string{"docker", "enable-docker", "firewall", "git", "gpg", "keys add", "keys list", "keys remove", "login cf", "mise", "packages", "paperclip", "ssh", "ssh-key", "user"}
	if !slices.Equal(names, want) {
		t.Fatalf("comandos do HomeOffice: %v", names)
	}
	for _, host := range []string{"desktop", "laptop", "homeprod", "homelab", "homeploy"} {
		for _, osID := range []string{"cachyos", "omarchy", "arch", "ubuntu"} {
			for _, command := range newMenuForOS(host, osID).directCommands() {
				if command.name == "gpg" {
					t.Fatalf("GPG separado apareceu em %s/%s", host, osID)
				}
			}
		}
	}
	if got := newMenuForOS("homeoffice-alan", "ubuntu").directCommands(); len(got) != 0 {
		t.Fatalf("HomeOffice fora do Arch: %v", got)
	}
}

func TestHomeOfficeActionsUseTheirOwnRoutes(t *testing.T) {
	p := identifyProfile("homeoffice-alan")
	for action, want := range map[string]string{
		"configure": "--homeoffice ssh", "generate": "--homeoffice generate",
		"setup-docker": "--homeoffice setup-docker", "setup-paperclip": "--homeoffice setup-paperclip",
		"setup-gpg": "--setup-gpg", "add": "--network add", "firewall": "--homeoffice firewall",
		"homeprod-packages": "--homeoffice packages", "homeprod-user": "--homeoffice user",
	} {
		args := actionArgs(p.menuAction(action))
		if got := strings.Join(args, " "); got != want || consoleActionForArgs(args) == nil {
			t.Errorf("%s: %q", action, got)
		}
	}
}

func TestHomeOfficeBasePackagesSkipTheBrowser(t *testing.T) {
	var calls []string
	var output strings.Builder
	c := sshConsole{output: &output, ask: func(promptKind, string) (string, error) { return "", nil },
		commands: sshCommands{interactive: func(args ...string) error {
			calls = append(calls, strings.Join(args, " "))
			return nil
		}}}
	if err := installArchBase(&c, true, homeProdBasePackages); err != nil {
		t.Fatal(err)
	}
	want := []string{"pacman -Syu --needed -- base-devel curl wget git sudo"}
	if !slices.Equal(calls, want) || strings.Contains(output.String(), "navegador") {
		t.Fatalf("chamadas: %v, saída: %s", calls, output.String())
	}
}

func TestHomeOfficePaperclipHasItsOwnTunnel(t *testing.T) {
	compose := homeOfficePaperclipCompose
	for _, want := range []string{"name: homeoffice-paperclip", "cloudflared:", "https://homeoffice.reesearch64.com", "--token-file"} {
		if !strings.Contains(compose, want) {
			t.Errorf("falta %q no Compose", want)
		}
	}
	for _, unwanted := range []string{"ports:", "kuma", "homeprod", "docker.sock"} {
		if strings.Contains(compose, unwanted) {
			t.Errorf("Compose não deveria conter %q", unwanted)
		}
	}
}

func TestHomeOfficeRequiresItsAccessApplication(t *testing.T) {
	for location, want := range map[string]bool{
		"https://reesearch64-homeprod.cloudflareaccess.com/cdn-cgi/access/login/homeoffice.reesearch64.com": true,
		"https://reesearch64-homeprod.cloudflareaccess.com/cdn-cgi/access/login/paperclip.reesearch64.com":  false,
		"https://outro.cloudflareaccess.com/cdn-cgi/access/login/homeoffice.reesearch64.com":                false,
	} {
		response := &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {location}}}
		if got := homeOfficeAccessRedirect(response); got != want {
			t.Errorf("%s: %v", location, got)
		}
	}
}
