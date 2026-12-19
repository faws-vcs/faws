package repository

import (
	"os"

	"github.com/faws-vcs/faws/faws/app"
)

type ReadArchiveParams struct {
	Directory string
}

func ReadArchive(params *ReadArchiveParams) {
	app.Open()
	defer func() {
		app.Close()
	}()

	if err := Open(params.Directory); err != nil {
		app.Fatal(err)
	}

	if err := Repo.ReadArchive(os.Stdin); err != nil {
		app.Fatal(err)
	}

	if err := Close(); err != nil {
		app.Fatal(err)
		return
	}
}
