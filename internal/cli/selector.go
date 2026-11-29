package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/pr0sp3ro/dirhaven/internal/config"
	"github.com/pr0sp3ro/dirhaven/internal/tmux"
)

func selectProject(path string, c config.Config) error {
	query := ""

	for {
		list, err := config.Projects(c)

		if err != nil {
			return err
		}

		if len(list) == 0 {
			fmt.Println("No projects found. Use dirhaven source add <path> or dirhaven project add <name> <path>.")
			return nil
		}

		for _, tool := range []string{"fzf", "tmux"} {
			if _, err := exec.LookPath(tool); err != nil {
				return fmt.Errorf("%s is required: %w", tool, err)
			}
		}

		sessions, err := tmux.NewTmux().Sessions()

		if err != nil {
			return err
		}

		var input bytes.Buffer

		for i, p := range list {
			star, active := " ", " "

			if p.Favorite {
				star = "*"
			}

			if sessions[tmux.SessionName(p.Path)] {
				active = "+"
			}

			// Numeric IDs keep names and paths separate from selection parsing.
			// Tabs put the name in its own field so search can skip markers and paths.
			fmt.Fprintf(&input, "%d\t%s %s\t%s\t %s%c", i, star, active, display(p.Name), display(p.Path), 0)
		}

		cmd := exec.Command(
			"fzf",
			"--read0",
			"--print0",
			"--delimiter=\t",
			"--with-nth=2..",
			// --nth counts fields of the --with-nth output, so 2 is the project name.
			"--nth=2",
			// Render field tabs as single spaces to keep the original layout.
			"--tabstop=1",
			"--layout=reverse",
			"--height=80%",
			"--prompt=Project> ",
			"--header=* favorite | + active | Enter: open | Ctrl-F: favorite | Esc: cancel",
			"--expect=enter,ctrl-f",
			"--no-multi",
			"--no-sort",
			"--print-query",
			"--query="+query,
		)

		// User defaults must not alter the output protocol or execute extra bindings.
		cmd.Env = append(os.Environ(), "FZF_DEFAULT_OPTS=", "FZF_DEFAULT_OPTS_FILE=")
		cmd.Stdin, cmd.Stderr = &input, os.Stderr
		out, err := cmd.Output()

		if err != nil {
			var exit *exec.ExitError

			if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 130) {
				return nil
			}

			return fmt.Errorf("fzf: %w", err)
		}

		fields := strings.Split(string(out), "\x00")

		if len(fields) < 3 {
			return fmt.Errorf("unexpected fzf output")
		}

		query = fields[0]
		key := fields[1]
		id, err := strconv.Atoi(strings.SplitN(fields[2], "\t", 2)[0])

		if err != nil || id < 0 || id >= len(list) {
			return fmt.Errorf("invalid fzf selection")
		}

		p := list[id]

		if key == "ctrl-f" {
			c, err = config.ToggleFavorite(path, p.Path)

			if err != nil {
				return err
			}

			continue
		}

		// Reload before opening to use edits made while fzf ran.
		c, err = config.ReadConfig(path)

		if err != nil {
			return err
		}

		p, err = config.ResolveProject(c, p.Path)

		if err != nil {
			return err
		}

		return tmux.OpenProject(p)
	}
}

func display(value string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return ' '
		}

		return r
	}, value)
}
