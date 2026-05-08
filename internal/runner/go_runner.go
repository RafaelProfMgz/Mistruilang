package runner

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

type GoRunner struct {
	timeout time.Duration
}

func NewGoRunner(timeout time.Duration) *GoRunner {
	return &GoRunner{timeout: timeout}
}

func (r *GoRunner) Run(parent context.Context, filePath string) string {
	ctx, cancel := context.WithTimeout(parent, r.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", filePath)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	if err := cmd.Run(); err != nil {
		if output.Len() == 0 {
			return "Erro: " + err.Error()
		}
		return output.String() + "\n\nErro: " + err.Error()
	}

	return output.String()
}
