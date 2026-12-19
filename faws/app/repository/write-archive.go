package repository

import (
	"io"
	"os"

	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/fs"
	"golang.org/x/term"
)

type WriteArchiveParams struct {
	Directory string
	Output    string
	Ref       []string
}

func WriteArchive(params *WriteArchiveParams) {
	app.Open()
	defer func() {
		app.Close()
	}()

	if err := Open(params.Directory); err != nil {
		app.Fatal(err)
	}

	var (
		writer io.Writer
		file   *os.File
		err    error
	)
	if params.Output == "-" {
		writer = os.Stdout
	} else if params.Output == "" {
		writer = os.Stdout
		if term.IsTerminal(int(os.Stdout.Fd())) {
			app.Fatal("I'm refusing to dump binary garbage to your terminal. if you really wanna do this, pass '-o -, --output -'")
		}
	} else {
		file, err = os.OpenFile(params.Output, os.O_CREATE|os.O_EXCL, fs.DefaultPublicPerm)
		if err != nil {
			app.Fatal(err)
		}
		writer = file
	}

	if err := Repo.WriteArchive(writer, params.Ref...); err != nil {
		app.Fatal(err)
	}
	if file != nil {
		file.Close()
	}

	if err := Close(); err != nil {
		app.Fatal(err)
		return
	}
}
