package sys

import (
	"os/exec"
	"strings"
)

func InitCheck() string {
	comm := exec.Command("ps", "-p", "1", "-o", "comm=")
	Out, err := comm.Output()
	if err != nil {
		return "Unknown"
	}
	return strings.TrimSuffix(string(Out), "\n")
}
