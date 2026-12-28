package snapctl

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/canonical/go-snapctl/log"
)

func run(subcommand string, subargs ...string) (string, error) {
	args := []string{subcommand}
	args = append(args, subargs...)

	log.Debugf("Executing 'snapctl %s'\n", strings.Join(args, " "))

	return commandResult(exec.Command("snapctl", args...).CombinedOutput())
}

func commandResult(output []byte, err error) (string, error) {
	message := strings.TrimSpace(string(output))
	if err != nil {
		if message == "" {
			return "", err
		}
		return "", fmt.Errorf("%w: %s", err, message)
	}

	return message, nil
}
