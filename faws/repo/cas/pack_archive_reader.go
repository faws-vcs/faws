package cas

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
)

type PackArchiveReader struct {
	file   *bufio.Reader
	offset int64
}

func (pack_archive_reader *PackArchiveReader) Open(reader io.Reader) (err error) {
	var prefix Prefix
	pack_archive_reader.file = bufio.NewReader(reader)
	_, err = io.ReadFull(pack_archive_reader.file, prefix[:])
	if err != nil {
		return
	}
	if prefix != archive_prefix {
		err = ErrPackArchiveNotExist
		return
	}
	return
}

func (pack_archive_reader *PackArchiveReader) Read(b []byte) (n int, err error) {
	n, err = pack_archive_reader.file.Read(b)
	pack_archive_reader.offset += int64(n)
	return
}

func (pack_archive_reader *PackArchiveReader) ReadByte() (b byte, err error) {
	b, err = pack_archive_reader.file.ReadByte()
	if err != nil {
		return
	}

	pack_archive_reader.offset++
	return
}

func (pack_archive_reader *PackArchiveReader) ReadObject() (offset int64, prefix Prefix, content []byte, err error) {
	for {
		var (
			entry          pack_archive_entry
			flag           [1]byte
			content_length uint64
		)

		offset = pack_archive_reader.offset

		_, err = io.ReadFull(pack_archive_reader, flag[:])
		if err != nil {
			return
		}
		entry.Flag = pack_archive_entry_flag(flag[0])

		if entry.Flag&pack_tbd_prefix != 0 {
			_, err = io.ReadFull(pack_archive_reader, entry.TBDPrefix[:])
			if err != nil {
				return
			}
			prefix = entry.TBDPrefix
		} else if entry.Flag&pack_part_prefix != 0 {
			prefix = Part
		} else if entry.Flag&pack_file_prefix != 0 {
			prefix = File
		} else if entry.Flag&pack_tree_prefix != 0 {
			prefix = Tree
		} else if entry.Flag&pack_commit_prefix != 0 {
			prefix = Commit
		} else {
			err = fmt.Errorf(
				"%w: no prefix: offset=%d, flag=%d",
				ErrPackArchiveBadEntry,
				offset,
				entry.Flag)
			return
		}

		if entry.Flag&pack_exists == 0 {
			// the object was deleted:
			if entry.Flag&pack_contains_data != 0 {
				content_length, err = binary.ReadUvarint(pack_archive_reader)
				if err != nil {
					return
				}
				if _, err = pack_archive_reader.file.Discard(int(content_length)); err != nil {
					return
				}
				// since this object was deleted, let's skip the content length
				continue
			}
		} else {
			// it exists:
			if entry.Flag&pack_contains_data != 0 {
				content_length, err = binary.ReadUvarint(pack_archive_reader)
				if err != nil {
					return
				}
				if content_length >= MaxObjectSize*2 {
					err = fmt.Errorf(
						"%w: invalid size of packed object: offset=%d, size=%d",
						ErrPackArchiveBadEntry,
						offset,
						content_length)
					return
				}
				entry.Content = make([]byte, content_length)
				_, err = io.ReadFull(pack_archive_reader, entry.Content)
				if err != nil {
					return
				}
				content = entry.Content
			}
		}

		// done!
		return
	}
}
