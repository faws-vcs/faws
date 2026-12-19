package read_archive

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var read_archive_cmd = cobra.Command{
	Use:     "read-archive",
	Short:   helpinfo.Text["read-archive"],
	GroupID: "repo",
	Run:     run_read_archive_cmd,
}

func init() {
	app.RepositoryDirFlag(&read_archive_cmd)
	root.RootCmd.AddCommand(&read_archive_cmd)
}

func run_read_archive_cmd(cmd *cobra.Command, args []string) {
	var params repository.ReadArchiveParams
	params.Directory = app.RepositoryDir(cmd)

	repository.ReadArchive(&params)
}
