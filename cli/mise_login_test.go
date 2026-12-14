package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestMiseLoginMenus(t *testing.T) {
	for _, hostname := range []string{"desktop", "laptop", "homelab", "homeprod"} {
		osID := "arch"
		if hostname == "laptop" {
			osID = "omarchy"
		}
		menu := newMenuForOS(hostname, osID)
		menu.screen = screenProgramming
		items := menu.items()
		index := slices.IndexFunc(items, func(item menuItem) bool { return item.goTo == screenMiseLogins })
		supported := hostname == "desktop" || hostname == "laptop" || hostname == "homeprod"
		if (index >= 0) != supported {
			t.Fatalf("submenu de login incompatível em %s: %v", hostname, items)
		}
		if !supported {
			continue
		}
		entry := items[index]
		next, _ := menu.selectItem(entry)
		list := next.(model)
		want := []string{"AWS", "Google Cloud", "Azure", "Railway", "GitHub", "GitLab", "Heroku", "Render", "Sentry", "Maple", "Axiom", "Linear", "Firebase", "Cloudflare CLI", "Cloudflare Wrangler", "Vercel", "Neon", "Expo (EAS)", "Claude Code", "Codex", "GitHub Copilot CLI", "Gemini CLI", "Antigravity CLI", "npm"}
		logins := miseLogins
		if hostname == "laptop" {
			want = []string{"Railway", "GitHub", "GitLab", "Sentry", "Axiom", "Linear", "Cloudflare CLI", "Cloudflare Wrangler", "Vercel", "Neon", "Claude Code", "Codex", "Antigravity CLI", "npm"}
			logins = slices.DeleteFunc(slices.Clone(miseLogins), func(login miseLogin) bool { return laptopSkippedMiseTools[login.tool] })
		}
		if got := menuTitles(list.items()); !slices.Equal(got, want) {
			t.Fatalf("ferramentas no menu: %v", got)
		}
		for index, item := range list.items() {
			next, _ := list.selectItem(item)
			page := next.(model)
			if !page.items()[0].disabled {
				t.Fatal("login disponível antes de verificar o executável")
			}
			page.dependency = dependencyResult{request: page.statusRequest}
			actions := page.items()
			if len(actions) != 1 || actions[0].title != "Fazer login" || actions[0].disabled || screenTitle(page.screen) != item.title {
				t.Fatalf("submenu de %s: %v", item.title, actions)
			}
			command, err := actionCommand(actions[0].action, actions[0].title)
			if err != nil || !slices.Equal(command.Args[1:], []string{"--mise-login", logins[index].argv[0]}) {
				t.Fatalf("ação de %s: %v, %v", item.title, command, err)
			}
		}
		list.height = 18
		last, _ := list.handleKey("up")
		view := last.(model).View()
		if !strings.Contains(view, "npm login") || lipgloss.Height(view) != list.height {
			t.Fatalf("último login não aparece no terminal compacto: %s", view)
		}
	}
}

func TestLaptopSkipsUnusedMiseTools(t *testing.T) {
	laptop := identifyProfile("laptop")
	for _, command := range []string{"aws", "gcloud", "az", "heroku", "render", "maple", "firebase", "eas", "copilot", "gemini"} {
		if laptop.supportsMiseLogin(command) || laptop.supportsMenuAction("omarchy", "mise-login-"+command) {
			t.Fatalf("login de %s disponível no Laptop", command)
		}
		if err := runMiseLogin(laptop, command, sshConsole{}); err == nil {
			t.Fatalf("login de %s aceito no Laptop", command)
		}
		if !identifyProfile("desktop").supportsMenuAction("cachyos", "mise-login-"+command) {
			t.Fatalf("login de %s deveria continuar no Desktop", command)
		}
	}
	asset, err := os.ReadFile(filepath.Join("..", "cachyos", "mise", "mise.toml"))
	if err != nil {
		t.Fatal(err)
	}
	filtered, err := withoutMiseTools(asset, laptopSkippedMiseTools)
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"awscli =", "gcloud =", "azure-cli =", "heroku =", `"github:render-oss/cli" =`, `"github:MapleTechLabs/maple" =`, "firebase =", `"npm:eas-cli" =`, "copilot =", "gemini ="} {
		if strings.Contains(string(filtered), removed) {
			t.Fatalf("%s continua no mise.toml do Laptop", removed)
		}
	}
	for _, kept := range []string{"[tools]", "gh =", "claude =", "codex =", "railway =", `"npm:vercel" =`, "go ="} {
		if !strings.Contains(string(filtered), kept) {
			t.Fatalf("%s deveria continuar no mise.toml do Laptop", kept)
		}
	}
	if _, err := withoutMiseTools([]byte("[tools]\ngo = \"latest\"\n"), map[string]bool{"awscli": true}); err == nil {
		t.Fatal("ferramenta ausente do mise.toml deveria ser recusada")
	}
}

func TestHomeProdMiseLoginUsesRemoteFlags(t *testing.T) {
	p := identifyProfile("homeprod")
	for page, flag := range map[screen]string{
		screenLoginAWS: "--remote", screenLoginGCloud: "--no-launch-browser", screenLoginAzure: "--use-device-code",
		screenLoginRailway: "--browserless", screenLoginGitHub: "--skip-ssh-key", screenLoginGitLab: "--device",
		screenLoginHeroku: "--interactive", screenLoginFirebase: "--no-localhost", screenLoginWrangler: "--device",
		screenLoginCodex: "--device-auth", screenLoginExpo: "--no-browser", screenLoginLinear: "--plaintext",
	} {
		login, _ := miseLoginForScreen(page)
		if slices.Contains(login.argv, flag) || !slices.Equal(login.forProfile(p).argv, append(slices.Clone(login.argv), flag)) ||
			!slices.Equal(login.forProfile(identifyProfile("desktop")).argv, login.argv) {
			t.Fatalf("opção remota de %s: %v", login.title, login.forProfile(p).argv)
		}
	}
	neon, _ := miseLoginForScreen(screenLoginNeon)
	if got := neon.forProfile(p).argv; !slices.Equal(got, []string{"neon", "profile", "create", "DEFAULT", "--api-key", "-"}) {
		t.Fatalf("login remoto do Neon: %v", got)
	}
	if got := neon.forProfile(identifyProfile("desktop")).argv; !slices.Equal(got, []string{"neon", "auth"}) {
		t.Fatalf("login local do Neon: %v", got)
	}
}

func TestHomeProdRunsHeadlessLoginCommands(t *testing.T) {
	for _, tt := range []struct {
		page screen
		name string
		flag string
	}{
		{screenLoginExpo, "eas", "--no-browser"},
		{screenLoginFirebase, "firebase", "--no-localhost"},
		{screenLoginLinear, "linear", "--plaintext"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			executable := filepath.Join(bin, tt.name)
			if err := os.WriteFile(executable, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
				t.Fatal(err)
			}
			login, _ := miseLoginForScreen(tt.page)
			var output bytes.Buffer
			var invoked []string
			var confirmed bool
			console := sshConsole{home: t.TempDir(), output: &output,
				ask: func(kind promptKind, label string) (string, error) {
					confirmed = kind == promptConfirm && strings.Contains(label, "sem criptografia")
					return "", nil
				},
				commands: sshCommands{
					capture:     func(string, ...string) (string, error) { return "", errors.New("não instalado no Mise") },
					interactive: func(args ...string) error { invoked = args; return nil },
				},
			}
			if err := login.forProfile(identifyProfile("homeprod")).run(&console); err != nil {
				t.Fatal(err)
			}
			want := []string{executable, "login", tt.flag}
			if tt.page == screenLoginLinear {
				want = slices.Insert(want, 1, "auth")
				if !confirmed {
					t.Fatal("login do Linear não pediu confirmação para salvar sem criptografia")
				}
			}
			if !slices.Equal(invoked, want) {
				t.Fatalf("comando executado: %v", invoked)
			}
			if tt.page == screenLoginFirebase && !strings.Contains(output.String(), "Cole o código") {
				t.Fatalf("instruções do Firebase ausentes: %q", output.String())
			}
		})
	}
}

func TestNeonAPIKeyUsesStdinAndHidesCredential(t *testing.T) {
	const fixture = "fixture-neon-api-key"
	for _, tt := range []struct {
		name            string
		confirm, cliErr error
	}{
		{name: "sucesso"},
		{name: "chave rejeitada", cliErr: errors.New("rejeitada: " + fixture)},
		{name: "cancelado", confirm: errActionCanceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			secret := []byte(fixture)
			var output bytes.Buffer
			var sent bool
			console := sshConsole{output: &output,
				ask: func(promptKind, string) (string, error) { return "", tt.confirm },
				commands: sshCommands{capture: func(input string, args ...string) (string, error) {
					sent = true
					if input != fixture+"\n" || !slices.Equal(args, []string{"neon", "profile", "create", "DEFAULT", "--api-key", "-"}) {
						t.Fatal("a chave não foi passada exclusivamente via stdin")
					}
					return fixture, tt.cliErr
				}},
			}
			login, _ := miseLoginForScreen(screenLoginNeon)
			args := login.forProfile(identifyProfile("homeprod")).argv
			err := saveNeonAPIKey(&console, args, func() ([]byte, error) {
				if tt.confirm != nil {
					t.Fatal("pediu a chave após cancelamento")
				}
				return secret, nil
			})
			if (err != nil) != (tt.confirm != nil || tt.cliErr != nil) || sent != (tt.confirm == nil) {
				t.Fatalf("resultado inesperado: erro %v; enviou %v", err, sent)
			}
			if strings.Contains(output.String(), fixture) || err != nil && strings.Contains(err.Error(), fixture) {
				t.Fatal("chave exposta na saída ou no erro")
			}
			if sent && !bytes.Equal(secret, make([]byte, len(secret))) {
				t.Fatal("buffer da chave não limpo")
			}
		})
	}
}

func TestMiseLoginDispatch(t *testing.T) {
	for _, tt := range []struct {
		name      string
		page      screen
		lookupErr error
		installed string
		wantArgs  []string
		wantErr   string
	}{
		{"GitHub", screenLoginGitHub, nil, "", []string{"--", "/mise/bin/gh", "auth", "login"}, ""},
		{"GitLab", screenLoginGitLab, nil, "", []string{"--", "/mise/bin/glab", "auth", "login"}, ""},
		{"Heroku instalado e inativo", screenLoginHeroku, errors.New("não está ativo"), "11.0.0", []string{"heroku@11.0.0", "--", "/mise/bin/heroku", "login"}, ""},
		{"Render instalado e inativo", screenLoginRender, errors.New("não está ativo"), "2.38.0", []string{"github:render-oss/cli@2.38.0", "--", "/mise/bin/render", "login"}, ""},
		{"Sentry", screenLoginSentry, nil, "", []string{"--", "/mise/bin/sentry", "auth", "login"}, ""},
		{"Maple instalado e inativo", screenLoginMaple, errors.New("não está ativo"), "0.4.0", []string{"github:MapleTechLabs/maple@0.4.0", "--", "/mise/bin/maple", "auth", "login"}, ""},
		{"Axiom", screenLoginAxiom, nil, "", []string{"--", "/mise/bin/axiom", "auth", "login", "--auto-login=false"}, ""},
		{"Expo EAS instalado e inativo", screenLoginExpo, errors.New("não está ativo"), "27.11.0", []string{"npm:eas-cli@27.11.0", "--", "/mise/bin/eas", "login"}, ""},
		{"Linear instalado e inativo", screenLoginLinear, errors.New("não está ativo"), "3.1.0", []string{"github:schpet/linear-cli@3.1.0", "--", "/mise/bin/linear", "auth", "login"}, ""},
		{"Claude Code", screenLoginClaude, nil, "", []string{"--", "/mise/bin/claude", "auth", "login"}, ""},
		{"Codex", screenLoginCodex, nil, "", []string{"--", "/mise/bin/codex", "login"}, ""},
		{"GitHub Copilot CLI", screenLoginCopilot, nil, "", []string{"--", "/mise/bin/copilot", "login"}, ""},
		{"Antigravity instalado e inativo", screenLoginAntigravity, errors.New("não está ativo"), "1.5.15", []string{"antigravity-cli@1.5.15", "--", "/mise/bin/agy", "acp", "--login"}, ""},
		{"GitHub ausente", screenLoginGitHub, errors.New("ferramenta ausente"), "", nil, "executável gh não encontrado"},
		{"AWS instalada e inativa", screenLoginAWS, errors.New("não está ativo"), "2.33.0", []string{"awscli@2.33.0", "--", "/mise/bin/aws", "login"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			login, ok := miseLoginForScreen(tt.page)
			if !ok {
				t.Fatal("login ausente")
			}
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			mise := filepath.Join(bin, "mise")
			if err := os.WriteFile(mise, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
				t.Fatal(err)
			}
			prefix := []string{"env", "MISE_AUTO_INSTALL=0", mise, "--cd", "/"}
			var invoked []string
			console := sshConsole{
				commands: sshCommands{
					capture: func(_ string, args ...string) (string, error) {
						path := "/mise/bin/" + login.argv[0] + "\n"
						switch {
						case slices.Equal(args, append(prefix, "--quiet", "which", login.argv[0])):
							return path, tt.lookupErr
						case slices.Equal(args, append(prefix, "--quiet", "latest", "--installed", login.tool)):
							return tt.installed + "\n", nil
						case tt.installed != "" && slices.Equal(args, append(prefix, "--quiet", "which", login.argv[0], "--tool", login.tool+"@"+tt.installed)):
							return path, nil
						}
						t.Fatalf("resolução inesperada: %v", args)
						return "", nil
					},
					interactive: func(args ...string) error {
						invoked = args
						return nil
					},
				},
			}
			err := login.run(&console)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) || invoked != nil {
					t.Fatalf("falha esperada %q, comando %v, erro %v", tt.wantErr, invoked, err)
				}
				return
			}
			want := append(append(prefix, "exec"), tt.wantArgs...)
			if err != nil || !slices.Equal(invoked, want) {
				t.Fatalf("execução: %v, erro %v, esperava %v", invoked, err, want)
			}
		})
	}
}

func TestGeminiLoginStartsInTemporaryWorkspace(t *testing.T) {
	login, _ := miseLoginForScreen(screenLoginGemini)
	home := t.TempDir()
	mise := filepath.Join(home, ".local", "bin", "mise")
	sdkTestFile(t, mise, "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(mise, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	var output bytes.Buffer
	var workspace string
	console := sshConsole{home: home, output: &output, commands: sshCommands{
		capture: func(string, ...string) (string, error) { return "/mise/bin/gemini\n", nil },
		interactive: func(args ...string) error {
			if len(args) != 10 || args[2] != mise || !slices.Equal(args[5:8], []string{"exec", "--", "env"}) || args[9] != "/mise/bin/gemini" {
				t.Fatalf("comando Gemini: %v", args)
			}
			workspace = strings.TrimPrefix(args[8], "--chdir=")
			if files, err := os.ReadDir(workspace); err != nil || len(files) != 0 {
				t.Fatalf("esperava diretório temporário vazio: %v, %v", files, err)
			}
			return nil
		},
	}}
	if err := login.run(&console); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(workspace); !errors.Is(err, os.ErrNotExist) || !strings.Contains(output.String(), "/auth") {
		t.Fatalf("diretório temporário ou instruções: %v, %q", err, output.String())
	}
}

func TestMiseLoginFallsBackToRealExecutableOnPATH(t *testing.T) {
	shims, bin := t.TempDir(), t.TempDir()
	t.Setenv("PATH", shims+string(os.PathListSeparator)+bin)
	mise, executable := filepath.Join(bin, "mise"), filepath.Join(bin, "az")
	for _, path := range []string{mise, executable} {
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(mise, filepath.Join(shims, "az")); err != nil {
		t.Fatal(err)
	}
	login, _ := miseLoginForScreen(screenLoginAzure)
	console := &sshConsole{commands: sshCommands{capture: func(string, ...string) (string, error) {
		return "", errors.New("ferramenta ausente no Mise")
	}}}
	args, err := login.command(console, exec.LookPath)
	if err != nil || !slices.Equal(args, []string{executable}) {
		t.Fatalf("execução pelo PATH: %v, erro %v", args, err)
	}
}
