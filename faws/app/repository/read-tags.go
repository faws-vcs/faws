package repository

import (
	"bufio"
	"encoding/hex"
	"os"
	"strings"

	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/repo/cas"
)

type ReadTagsParams struct {
	Directory string
}

func ReadTags(params *ReadTagsParams) {
	app.Open()
	defer func() {
		app.Close()
	}()

	if err := Open(params.Directory); err != nil {
		app.Fatal(err)
	}

	r := bufio.NewScanner(os.Stdin)
	r.Split(bufio.ScanLines)

	for r.Scan() {
		if strings.HasPrefix(r.Text(), "#") {
			continue
		}

		var commit_hash cas.ContentID
		commit_hash_hex, tag_name, found := strings.Cut(r.Text(), " ")
		if !found {
			app.Fatal("malformed tag line: ", r.Text())
		}

		n, err := hex.Decode(commit_hash[:], []byte(commit_hash_hex))
		if err != nil {
			app.Fatal(err)
		}
		if n != cas.ContentIDSize {
			app.Fatal("invalid contentID size")
		}

		if err = Repo.WriteTag(tag_name, commit_hash); err != nil {
			app.Fatal(err)
		}
	}

	if err := r.Err(); err != nil {
		app.Fatal(err)
	}
	if err := Close(); err != nil {
		app.Fatal(err)
		return
	}
}
