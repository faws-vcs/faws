package cas

import (
	"encoding/binary"
	"io"
)

// PackArchiveWriter is a specialized helper for generating raw,
// unindexed archive files.
// This is not usually recommended: generally Faws should maintain its own list,
// of archive files using an index:
// such as with 'faws repack'
//
// this helper struct strongly corresponds with the 'faws write-archive' command.
type PackArchiveWriter struct {
	file   io.Writer
	offset int64
}

func (pack_archive_writer *PackArchiveWriter) Open(writer io.Writer) (err error) {
	pack_archive_writer.file = writer
	if _, err = pack_archive_writer.file.Write(archive_prefix[:]); err != nil {
		return
	}
	pack_archive_writer.offset = 4
	return
}

func (pack_archive_writer *PackArchiveWriter) WriteObject(prefix Prefix, data []byte) (offset int64, err error) {
	var entry pack_archive_entry
	entry.Flag = pack_exists
	if prefix == Part {
		entry.Flag |= pack_part_prefix
	} else if prefix == File {
		entry.Flag |= pack_file_prefix
	} else if prefix == Tree {
		entry.Flag |= pack_tree_prefix
	} else if prefix == Commit {
		entry.Flag |= pack_commit_prefix
	} else {
		entry.Flag |= pack_tbd_prefix
		entry.TBDPrefix = prefix
	}
	if len(data) > 0 {
		entry.Flag |= pack_contains_data
		entry.Content = data
	}

	offset = pack_archive_writer.offset

	// each entry is at least a flag, if nothing else.
	_, err = pack_archive_writer.file.Write([]byte{byte(entry.Flag)})
	if err != nil {
		return
	}
	pack_archive_writer.offset++

	// the entry is using a special prefix
	if entry.Flag&pack_tbd_prefix != 0 {
		if _, err = pack_archive_writer.file.Write(entry.TBDPrefix[:]); err != nil {
			return
		}
		pack_archive_writer.offset += PrefixSize
	}

	// the entry contains data: we must encode its length and data
	if entry.Flag&pack_contains_data != 0 {
		var content_length [10]byte
		content_length_width := binary.PutUvarint(content_length[:], uint64(len(entry.Content)))
		_, err = pack_archive_writer.file.Write(content_length[:content_length_width])
		if err != nil {
			return
		}
		pack_archive_writer.offset += int64(content_length_width)
		_, err = pack_archive_writer.file.Write(entry.Content)
		if err != nil {
			return
		}
		pack_archive_writer.offset += int64(len(entry.Content))
	}

	return

}
