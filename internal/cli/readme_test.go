package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestReadmeCommandsUseRealFlags(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	flag := regexp.MustCompile(`--[a-z][a-z-]*`)
	quoted := regexp.MustCompile(`"[^"]*"|'[^']*'`)
	inFence := false
	for n, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
			continue
		}
		fields := strings.Fields(quoted.ReplaceAllString(line, "x"))
		if !inFence || len(fields) < 2 || (fields[0] != "nav" && fields[0] != "./nav") {
			continue
		}
		cmd, _, err := rootCmd.Find(fields[1:])
		if err != nil || cmd == rootCmd {
			t.Errorf("README:%d: unknown command: %s", n+1, line)
			continue
		}
		code, _, _ := strings.Cut(quoted.ReplaceAllString(line, "x"), " #")
		for _, f := range flag.FindAllString(code, -1) {
			if cmd.Flags().Lookup(f[2:]) == nil {
				t.Errorf("README:%d: %s has no flag %s", n+1, cmd.Name(), f)
			}
		}
	}
}
