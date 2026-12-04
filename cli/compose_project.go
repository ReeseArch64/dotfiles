package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func startComposeProject(c *sshConsole, docker []string, dir, project, template string) error {
	compose := strings.NewReplacer("@UID@", strconv.Itoa(os.Geteuid()), "@GID@", strconv.Itoa(os.Getegid())).Replace(template)
	args := append(docker, "compose", "--project-name", project, "--project-directory", dir, "--env-file", "/dev/null", "-f", "-")
	if _, err := c.commands.capture(compose, append(args, "config", "--quiet")...); err != nil {
		return fmt.Errorf("validar Docker Compose de %s: %w", project, err)
	}
	if _, err := c.commands.capture(compose, append(args, "up", "-d")...); err != nil {
		return fmt.Errorf("subir %s: %w", project, err)
	}
	status, err := c.commands.capture(compose, append(args, "ps")...)
	if err != nil {
		return fmt.Errorf("stack iniciada, mas não foi possível consultar o estado dos contêineres: %w", err)
	}
	fmt.Fprintln(c.output, strings.TrimSpace(status))
	return nil
}
