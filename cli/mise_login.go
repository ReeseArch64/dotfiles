package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/charmbracelet/x/term"
)

type miseLogin struct {
	page  screen
	title string
	tool  string
	argv  []string
}

var miseLogins = []miseLogin{
	{screenLoginAWS, "AWS", "awscli", []string{"aws", "login"}},
	{screenLoginGCloud, "Google Cloud", "gcloud", []string{"gcloud", "auth", "login"}},
	{screenLoginAzure, "Azure", "azure-cli", []string{"az", "login"}},
	{screenLoginRailway, "Railway", "railway", []string{"railway", "login"}},
	{screenLoginGitHub, "GitHub", "gh", []string{"gh", "auth", "login"}},
	{screenLoginGitLab, "GitLab", "glab", []string{"glab", "auth", "login"}},
	{screenLoginHeroku, "Heroku", "heroku", []string{"heroku", "login"}},
	{screenLoginRender, "Render", "github:render-oss/cli", []string{"render", "login"}},
	{screenLoginSentry, "Sentry", "github:getsentry/cli", []string{"sentry", "auth", "login"}},
	{screenLoginMaple, "Maple", "github:MapleTechLabs/maple", []string{"maple", "auth", "login"}},
	{screenLoginAxiom, "Axiom", "github:axiomhq/cli", []string{"axiom", "auth", "login", "--auto-login=false"}},
	{screenLoginLinear, "Linear", "github:schpet/linear-cli", []string{"linear", "auth", "login"}},
	{screenLoginFirebase, "Firebase", "firebase", []string{"firebase", "login"}},
	{screenLoginCloudflare, "Cloudflare CLI", "npm:cf", []string{"cf", "auth", "login"}},
	{screenLoginWrangler, "Cloudflare Wrangler", "wrangler", []string{"wrangler", "login"}},
	{screenLoginVercel, "Vercel", "npm:vercel", []string{"vercel", "login"}},
	{screenLoginNeon, "Neon", "npm:neon", []string{"neon", "auth"}},
	{screenLoginExpo, "Expo (EAS)", "npm:eas-cli", []string{"eas", "login"}},
	{screenLoginClaude, "Claude Code", "claude", []string{"claude", "auth", "login"}},
	{screenLoginCodex, "Codex", "codex", []string{"codex", "login"}},
	{screenLoginCopilot, "GitHub Copilot CLI", "copilot", []string{"copilot", "login"}},
	{screenLoginGemini, "Gemini CLI", "gemini", []string{"gemini"}},
	{screenLoginAntigravity, "Antigravity CLI", "antigravity-cli", []string{"agy", "acp", "--login"}},
	{screenLoginNPM, "npm", "node", []string{"npm", "login"}},
}

// The Laptop does not install these Mise tools, so it neither installs them
// nor offers their logins. The Desktop and HomeProd keep all of them.
var laptopSkippedMiseTools = map[string]bool{
	"awscli": true, "gcloud": true, "azure-cli": true, "heroku": true,
	"github:render-oss/cli": true, "github:MapleTechLabs/maple": true, "firebase": true,
	"npm:eas-cli": true, "copilot": true, "gemini": true,
}

// supportsMiseLogin reports whether the profile offers the login of the
// command, such as "aws" for AWS.
func (p profile) supportsMiseLogin(command string) bool {
	for _, login := range miseLogins {
		if login.argv[0] == command {
			if p.prefix == "homeoffice" {
				return command == "cf"
			}
			return p.prefix != "laptop" || !laptopSkippedMiseTools[login.tool]
		}
	}
	return false
}

func miseLoginForScreen(page screen) (miseLogin, bool) {
	for _, login := range miseLogins {
		if login.page == page {
			return login, true
		}
	}
	return miseLogin{}, false
}

func (login miseLogin) commandLine() string {
	if login.page == screenLoginGemini {
		return "Use /auth para entrar e /quit para voltar"
	}
	return strings.Join(login.argv, " ")
}

func (login miseLogin) forProfile(device profile) miseLogin {
	if device.prefix == "homeoffice" && login.page == screenLoginCloudflare {
		login.argv = append(slices.Clone(login.argv), "--no-browser")
		return login
	}
	if device.prefix != "homeprod" {
		return login
	}
	var flags []string
	switch login.page {
	case screenLoginAWS:
		flags = []string{"--remote"}
	case screenLoginGCloud:
		flags = []string{"--no-launch-browser"}
	case screenLoginAzure:
		flags = []string{"--use-device-code"}
	case screenLoginRailway:
		flags = []string{"--browserless"}
	case screenLoginGitHub:
		flags = []string{"--skip-ssh-key"}
	case screenLoginGitLab:
		flags = []string{"--device"}
	case screenLoginHeroku:
		flags = []string{"--interactive"}
	case screenLoginLinear:
		flags = []string{"--plaintext"}
	case screenLoginFirebase:
		flags = []string{"--no-localhost"}
	case screenLoginWrangler:
		flags = []string{"--device"}
	case screenLoginNeon:
		login.argv = []string{"neon", "profile", "create", "DEFAULT", "--api-key", "-"}
	case screenLoginExpo:
		flags = []string{"--no-browser"}
	case screenLoginCodex:
		flags = []string{"--device-auth"}
	}
	login.argv = append(slices.Clone(login.argv), flags...)
	return login
}

func runMiseLogin(device profile, name string, console sshConsole) error {
	homeprod := device.isArchVPS(systemOSID())
	if (!homeprod && device.sshKeyName() == "") || os.Geteuid() == 0 {
		return errors.New("execute o login no Desktop, Laptop ou HomeProd Arch como usuário normal")
	}
	if !device.supportsMiseLogin(name) {
		return errors.New("CLI de login indisponível neste perfil")
	}
	for _, login := range miseLogins {
		if login.argv[0] != name {
			continue
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		console.home = home
		if homeprod && login.page != screenLoginNeon && login.page != screenLoginExpo && login.page != screenLoginFirebase && login.page != screenLoginLinear {
			fmt.Fprintln(console.output, "Se o login mostrar um link ou código, abra-o no navegador do seu computador. Alguns serviços exigem token ou autorização adicional para ambientes sem navegador.")
		}
		return login.forProfile(device).run(&console)
	}
	return errors.New("CLI de login inválida")
}

func (login miseLogin) run(console *sshConsole) error {
	args, err := login.command(console, exec.LookPath)
	if err != nil {
		return err
	}
	if login.page == screenLoginGemini {
		workspace, err := os.MkdirTemp("", "dotfiles-gemini-login-*")
		if err != nil {
			return fmt.Errorf("criar pasta temporária para o Gemini: %w", err)
		}
		defer os.RemoveAll(workspace)
		// Keep Mise resolution outside projects and give the Gemini session an empty workspace.
		args = slices.Insert(args, len(args)-1, "env", "--chdir="+workspace)
		fmt.Fprintln(console.output, "Use /auth para escolher a autenticação e /quit para voltar ao menu.")
	}
	args = append(args, login.argv[1:]...)
	switch {
	case login.page == screenLoginNeon && slices.Contains(login.argv, "--api-key"):
		return saveNeonAPIKey(console, args, console.readNeonAPIKey)
	case login.page == screenLoginFirebase && slices.Contains(login.argv, "--no-localhost"):
		fmt.Fprintln(console.output, "Firebase: abra a URL no navegador do seu computador e conclua o login na VPS. Cole o código se o Firebase pedir; se ele exibir um comando de conclusão, execute-o na VPS.")
	case login.page == screenLoginLinear && slices.Contains(login.argv, "--plaintext"):
		if err := console.confirm("O Linear pode mover também chaves existentes para o arquivo privado de credenciais, sem criptografia. Continuar?"); err != nil {
			return err
		}
	}
	if err := console.commands.interactive(args...); err != nil {
		return fmt.Errorf("login de %s: %w", login.title, err)
	}
	return nil
}

func saveNeonAPIKey(console *sshConsole, args []string, readKey func() ([]byte, error)) error {
	fmt.Fprintln(console.output, "Crie uma API key em https://console.neon.tech/app/settings/api-keys no seu computador. A chave será salva pelo Neon CLI no perfil DEFAULT da VPS.")
	if err := console.confirm("Configurar ou substituir o perfil DEFAULT do Neon nesta máquina?"); err != nil {
		return err
	}
	secret, err := readKey()
	defer clear(secret)
	if err != nil {
		return fmt.Errorf("ler API key do Neon: %w", err)
	}
	key := bytes.TrimSpace(secret)
	if len(key) == 0 {
		return errors.New("API key do Neon vazia")
	}
	// Do not forward CLI output: it may contain credentials on error.
	if _, err := console.commands.capture(string(key)+"\n", args...); err != nil {
		return errors.New("Neon CLI não salvou a chave: confirme a validade da API key, a conexão com o Neon e se a CLI está atualizada")
	}
	fmt.Fprintln(console.output, "API key configurada no perfil DEFAULT do Neon.")
	return nil
}

func (c *sshConsole) readNeonAPIKey() ([]byte, error) {
	var secret []byte
	read := func() error {
		tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			return errors.New("abra uma sessão SSH interativa para informar a chave")
		}
		defer tty.Close()
		fmt.Fprint(tty, "API key do Neon (entrada oculta): ")
		secret, err = term.ReadPassword(tty.Fd())
		fmt.Fprintln(tty)
		return err
	}
	if c.withTerminal != nil {
		err := c.withTerminal(read)
		return secret, err
	}
	err := read()
	return secret, err
}

func (login miseLogin) command(console *sshConsole, lookup func(string) (string, error)) ([]string, error) {
	name := login.argv[0]
	mise := findMise(console.home, lookup)
	if args := installedMiseTool(console.commands, mise, name, login.tool); args != nil {
		return args, nil
	}
	if path := findExecutable(lookup, name, mise); path != "" {
		return []string{path}, nil
	}
	return nil, fmt.Errorf("executável %s não encontrado no Mise nem no PATH. Verifique Programação → Mise", name)
}
