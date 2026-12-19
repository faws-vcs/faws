package repository

import "github.com/faws-vcs/faws/faws/app"

type WriteTagsParams struct {
	Directory string
}

func WriteTags(params *WriteTagsParams) {
	app.Open()
	defer func() {
		app.Close()
	}()

	if err := Open(params.Directory); err != nil {
		app.Fatal(err)
	}

	tags, err := Repo.Tags()
	if err != nil {
		app.Fatal(err)
	}

	for _, tag := range tags {
		app.Info(tag.CommitHash, tag.Name)
	}

	if err := Close(); err != nil {
		app.Fatal(err)
		return
	}

}
