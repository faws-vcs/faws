package ls_tag

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var tag_cmd = cobra.Command{
	Use:     "tag [name]",
	Short:   helpinfo.Text["tag"],
	GroupID: "repo",
	Run:     run_tag_cmd,
}

func init() {
	app.RepositoryDirFlag(&tag_cmd)
	root.RootCmd.AddCommand(&tag_cmd)
}

func run_tag_cmd(cmd *cobra.Command, args []string) {
	var params = repository.ListTagsParams{
		Directory: app.RepositoryDir(cmd),
	}
	if len(args) > 0 {
		params.Name = args[0]
	}
	repository.ListTags(&params)
}
