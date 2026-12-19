package rm

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var rm_cmd = cobra.Command{
	Use:     "rm pathspec",
	Short:   helpinfo.Text["rm"],
	GroupID: "repo",
	Run:     run_rm_cmd,
}

func init() {
	app.RepositoryDirFlag(&rm_cmd)
	root.RootCmd.AddCommand(&rm_cmd)
}

func run_rm_cmd(cmd *cobra.Command, args []string) {
	var params = repository.RemoveFileParams{
		Directory: app.RepositoryDir(cmd),
	}
	if len(args) != 0 {
		params.Pattern = args[0]
	}
	repository.RemoveFile(&params)
}
