// Package main contains the logic for the "user" command
package main

import (
	"errors"
	"log"
	"os/exec"

	"github.com/oalders/is/types"
)

// Run "is user ...".
func (r *UserCmd) Run(ctx *types.Context) error {
	if ctx.Debug {
		log.Printf("Running \"sudo -n true\"\n")
	}
	cmd := exec.CommandContext(ctx.Context, "sudo", "-n", "true")
	err := cmd.Run()
	if err == nil {
		ctx.Success = true
		return nil
	}
	if e := (&exec.ExitError{}); errors.Is(err, exec.ErrNotFound) || errors.As(err, &e) {
		// A timeout or Ctrl-C kill is also an ExitError; only this log tells it apart.
		if ctx.Debug {
			log.Printf("💥 %v\n", err)
		}
		return nil
	}
	return err //nolint:wrapcheck
}
