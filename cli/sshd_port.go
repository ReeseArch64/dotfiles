package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// systemctl pode retornar antes de o socket estar pronto na primeira execução.
func waitSSHPort(port string) error {
	var err error
	for attempt := 0; attempt < 10; attempt++ {
		if attempt > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		err = probeSSHPort(port)
		if err == nil {
			return nil
		}
	}
	return err
}

// Verifica o banner SSH sem tentar autenticar. Não exige authorized_keys.
func probeSSHPort(port string) error {
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return errors.New("porta SSH inválida")
	}
	for _, host := range []string{"127.0.0.1", "::1"} {
		if probeSSHAddress(host, port) {
			return nil
		}
	}
	return fmt.Errorf("porta %s não respondeu como servidor SSH local", port)
}

func probeSSHAddress(host, port string) bool {
	connection, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 250*time.Millisecond)
	if err != nil {
		return false
	}
	defer connection.Close()
	_ = connection.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	reader := bufio.NewReaderSize(connection, 512)
	for range 10 {
		line, err := reader.ReadSlice('\n')
		if err != nil {
			return false
		}
		if strings.HasPrefix(string(line), "SSH-2.0-") {
			return true
		}
	}
	return false
}
