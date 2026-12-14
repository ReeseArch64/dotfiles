package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Each device keeps a single SSH key. A key that already exists keeps its
// name, and the profile's name is used only when the device has none.

// existingSSHKeys lists the private keys in an SSH directory, recognized by
// the PEM header on their first line, whatever their names.
func existingSSHKeys(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var keys []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() || strings.HasSuffix(entry.Name(), ".pub") {
			continue
		}
		file, err := os.Open(filepath.Join(directory, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("verificar ~/.ssh/%s: %w", entry.Name(), err)
		}
		line, _ := bufio.NewReader(file).ReadString('\n')
		file.Close()
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "-----BEGIN ") && strings.HasSuffix(line, "PRIVATE KEY-----") {
			keys = append(keys, entry.Name())
		}
	}
	slices.Sort(keys)
	return keys, nil
}

// deviceSSHKey returns the device's key name and whether it already exists.
func deviceSSHKey(directory, preferred string) (string, bool, error) {
	keys, err := existingSSHKeys(directory)
	if err != nil {
		return "", false, err
	}
	switch len(keys) {
	case 0:
		return preferred, false, nil
	case 1:
		return keys[0], true, nil
	}
	return "", false, fmt.Errorf("~/.ssh tem %d chaves privadas (%s). Cada dispositivo usa uma só chave: mantenha a deste dispositivo e mova as outras para fora de ~/.ssh",
		len(keys), strings.Join(keys, ", "))
}

// sshKeyFor resolves the key without failing, for status checks that only
// compare files: with several keys it keeps the profile's name.
func sshKeyFor(home, preferred string) string {
	if name, _, err := deviceSSHKey(filepath.Join(home, ".ssh"), preferred); err == nil {
		return name
	}
	return preferred
}
