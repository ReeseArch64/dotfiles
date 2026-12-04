package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"path/filepath"
)

//go:embed assets/homeprod-paperclip.Dockerfile
var paperclipDockerfile []byte

// Moby seccomp/v0.3.0, the baseline used by Docker Engine 29.10.1.
// See arch/homeprod/paperclip/MOBY-LICENSE.txt for the upstream license.
//
//go:embed assets/paperclip-seccomp/default.json
var paperclipDefaultSeccomp []byte

func paperclipSeccompProfile() ([]byte, error) {
	var profile map[string]json.RawMessage
	if err := json.Unmarshal(paperclipDefaultSeccomp, &profile); err != nil {
		return nil, err
	}
	var syscalls []json.RawMessage
	if err := json.Unmarshal(profile["syscalls"], &syscalls); err != nil {
		return nil, err
	}
	// On amd64 the first argument holds clone/unshare flags. Permit only requests
	// containing CLONE_NEWUSER, and leave clone3 on Moby's default fallback.
	// Mount operations still require capabilities inside the new user namespace;
	// no capabilities are granted to the main container.
	syscalls = append(syscalls,
		json.RawMessage(`{"names":["clone","unshare"],"action":"SCMP_ACT_ALLOW","args":[{"index":0,"value":268435456,"valueTwo":268435456,"op":"SCMP_CMP_MASKED_EQ"}]}`),
		json.RawMessage(`{"names":["mount","umount2","pivot_root"],"action":"SCMP_ACT_ALLOW"}`),
	)
	encoded, err := json.Marshal(syscalls)
	if err != nil {
		return nil, err
	}
	profile["syscalls"] = encoded
	return json.MarshalIndent(profile, "", "  ")
}

func preparePaperclipRuntime(dir string) (string, error) {
	image := filepath.Join(dir, "image")
	if err := privateBackupDirectory(image); err != nil {
		return "", fmt.Errorf("preparar contexto isolado de build: %w", err)
	}
	if err := writeConfigAtomic(filepath.Join(image, "Dockerfile"), paperclipDockerfile, 0600); err != nil {
		return "", err
	}
	profile, err := paperclipSeccompProfile()
	if err != nil {
		return "", fmt.Errorf("gerar perfil seccomp do Codex: %w", err)
	}
	path := filepath.Join(dir, "codex-seccomp.json")
	if err := writeConfigAtomic(path, profile, 0600); err != nil {
		return "", err
	}
	return path, nil
}
