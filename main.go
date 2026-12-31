// The main package is the command line runner for the is command.
package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	"github.com/oalders/is/types"
	"github.com/posener/complete"
	"github.com/willabides/kongplete"
)

func main() {
	//nolint:lll,govet,nolintlint
	var API struct {
		Arch    ArchCmd          `cmd:"" help:"Check arch e.g. \"is arch like x64\""`
		Audio   AudioCmd         `cmd:"" help:"Check audio attributes. e.g. \"is audio level gt 50\""`
		Battery BatteryCmd       `cmd:"" help:"Check battery attributes. e.g. \"is battery state eq charging\""`
		CLI     CLICmd           `cmd:"" help:"Check cli version. e.g. \"is cli version tmux gte 3\""`
		Debug   bool             `help:"turn on debugging statements"`
		FSO     FSOCmd           `cmd:"" help:"Check fso (file system object). e.g. \"is fso age gte 3 days\""`
		Known   KnownCmd         `cmd:""`
		OS      OSCmd            `cmd:"" help:"Check OS attributes. e.g. \"is os name eq darwin\""`
		There   ThereCmd         `cmd:"" help:"Check if command exists. e.g. \"is there git\""`
		User    UserCmd          `cmd:"" help:"Info about current user. e.g. \"is user sudoer\""`
		Var     VarCmd           `cmd:"" help:"Check environment variables. e.g. \"is var EDITOR eq nvim\""`
		Version kong.VersionFlag `help:"Print version to screen"`

		InstallCompletions kongplete.InstallCompletions `cmd:"" help:"install shell completions. e.g. \"is install-completions\" and then run the command which is printed to your terminal to get completion in your current session. add the command to a .bashrc or similar to get completion across all sessions."` //nolint:lll
	}

	parser := kong.Must(
		&API,
		kong.Name("is"),
		kong.Description("an inspector for your environment"),
		kong.UsageOnError(),
		kong.Vars{"version": "0.14.4"},
		kong.Exit(func(code int) {
			if code != 0 {
				code = 1
			}
			os.Exit(code)
		}),
	)

	// Complete treats any non-empty COMP_LINE as a completion request, so only
	// call it for bash's "<bin> <cmd or its path> <word> <prev>" or zsh/fish's "<bin>".
	if len(os.Args) == 1 || (len(os.Args) == 4 && filepath.Base(os.Args[1]) == parser.Model.Name) {
		kongplete.Complete(
			parser,
			kongplete.WithPredictor("file", complete.PredictFiles("*")),
		)
	}

	runCtx, err := parser.Parse(os.Args[1:])
	parser.FatalIfErrorf(err)

	// Cancel on Ctrl-C or SIGTERM too, so that CLIs we run (which have their
	// own process group and so miss terminal signals) are cleaned up.
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalCtx.Done()
		stop() // let a second Ctrl-C kill us outright
	}()
	ctx, cancel := context.WithTimeout(signalCtx, 5*time.Second)

	runContext := types.Context{Context: ctx, Debug: API.Debug}
	err = runCtx.Run(&runContext)
	if err != nil {
		err = errors.New(sanitize(err.Error()))
	}
	runCtx.FatalIfErrorf(err)

	exitCode := 1
	if runContext.Success {
		exitCode = 0
	}
	cancel() // Cancel context before exiting
	stop()
	os.Exit(exitCode)
}
