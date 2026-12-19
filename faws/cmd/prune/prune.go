package prune

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var prune_cmd = cobra.Command{
	Use:     "prune",
	Short:   helpinfo.Text["prune"],
	GroupID: "repo",
	Run:     run_prune_cmd,
}

func init() {
	app.RepositoryDirFlag(&prune_cmd)
	root.RootCmd.AddCommand(&prune_cmd)
}

func run_prune_cmd(cmd *cobra.Command, args []string) {
	var params repository.PruneCacheParams
	params.Directory = app.RepositoryDir(cmd)
	repository.PruneCache(&params)
}
