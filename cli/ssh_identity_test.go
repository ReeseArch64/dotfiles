package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testPrivateKey = "-----BEGIN OPENSSH PRIVATE KEY-----\nfixture\n-----END OPENSSH PRIVATE KEY-----\n"

func TestDeviceSSHKeyKeepsTheExistingKey(t *testing.T) {
	directory := t.TempDir()
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(directory, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("config", "Host *\n")
	write("known_hosts", "host ssh-ed25519 AAAA\n")
	write("authorized_keys", "ssh-ed25519 AAAA laptop\n")
	if name, exists, err := deviceSSHKey(directory, "id_laptop"); err != nil || exists || name != "id_laptop" {
		t.Fatalf("sem chaves: %q, %t, %v", name, exists, err)
	}

	write("id_ed25519", testPrivateKey)
	write("id_ed25519.pub", "ssh-ed25519 AAAA laptop\n")
	if name, exists, err := deviceSSHKey(directory, "id_laptop"); err != nil || !exists || name != "id_ed25519" {
		t.Fatalf("chave com outro nome deveria ser mantida: %q, %t, %v", name, exists, err)
	}
	if got := sshKeyFor(filepath.Dir(directory), "id_laptop"); got != "id_laptop" {
		t.Fatalf("home sem ~/.ssh deveria usar o nome do perfil: %q", got)
	}

	write("id_rsa", "-----BEGIN RSA PRIVATE KEY-----\nfixture\n")
	if _, _, err := deviceSSHKey(directory, "id_laptop"); err == nil || !strings.Contains(err.Error(), "id_ed25519, id_rsa") {
		t.Fatalf("duas chaves deveriam ser recusadas: %v", err)
	}
}

func TestGenerateRefusesSecondKey(t *testing.T) {
	home := t.TempDir()
	directory := filepath.Join(home, ".ssh")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "id_ed25519"), []byte(testPrivateKey), 0600); err != nil {
		t.Fatal(err)
	}
	c := sshConsole{home: home, keyName: "id_laptop", commands: sshCommands{
		capture:     func(string, ...string) (string, error) { t.Fatal("comando inesperado"); return "", nil },
		interactive: func(...string) error { t.Fatal("comando inesperado"); return nil },
	}}
	if err := c.generate(); err == nil || !strings.Contains(err.Error(), "~/.ssh/id_ed25519") {
		t.Fatalf("geração deveria ser recusada: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(directory, "id_laptop")); !os.IsNotExist(err) {
		t.Fatalf("nova chave criada: %v", err)
	}
}

func TestMenuBlocksKeyGenerationWhenKeyExists(t *testing.T) {
	m := newMenuForOS("laptop", "omarchy")
	m.screen = screenSSH
	m.status = networkStatus{loaded: true, identity: "id_laptop"}
	for _, item := range m.items() {
		if item.action == "generate" {
			if !item.disabled || !strings.Contains(item.desc, "~/.ssh/id_laptop") {
				t.Fatalf("Criar chave SSH deveria estar bloqueado: %+v", item)
			}
			return
		}
	}
	t.Fatal("Criar chave SSH ausente")
}
