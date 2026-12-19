package read_tags

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var read_tags_cmd = cobra.Command{
	Use:     "read-tags",
	Short:   helpinfo.Text["read-tags"],
	GroupID: "repo",
	Run:     run_read_tags_cmd,
}

func init() {
	app.RepositoryDirFlag(&read_tags_cmd)
	root.RootCmd.AddCommand(&read_tags_cmd)
}

func run_read_tags_cmd(cmd *cobra.Command, args []string) {
	// use working directory as default repository location
	var params = repository.ReadTagsParams{
		Directory: app.RepositoryDir(cmd),
	}
	repository.ReadTags(&params)
}
