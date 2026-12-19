package write_tree

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var write_tree_cmd = cobra.Command{
	Use:     "write-tree",
	Short:   helpinfo.Text["write-tree"],
	GroupID: "repo",
	Run:     run_write_tree_cmd,
}

func init() {
	app.RepositoryDirFlag(&write_tree_cmd)
	root.RootCmd.AddCommand(&write_tree_cmd)
}

func run_write_tree_cmd(cmd *cobra.Command, args []string) {
	var params = repository.WriteTreeParams{
		Directory: app.RepositoryDir(cmd),
	}
	repository.WriteTree(&params)
}
