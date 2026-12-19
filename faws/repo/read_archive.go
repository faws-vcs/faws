package repo

import (
	"errors"
	"io"

	"github.com/faws-vcs/faws/faws/repo/cas"
)

func (repo *Repository) ReadArchive(reader io.Reader) (err error) {
	var archive_reader cas.PackArchiveReader
	if err = archive_reader.Open(reader); err != nil {
		return
	}

	var (
		prefix  cas.Prefix
		content []byte
	)

	for {
		_, prefix, content, err = archive_reader.ReadObject()
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = nil
				return
			}
			return
		}

		_, _, err = repo.objects.Store(prefix, content)
		if err != nil {
			return
		}
	}
}
