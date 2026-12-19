package write_tags

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var write_tags_cmd = cobra.Command{
	Use:     "write-tags",
	Short:   helpinfo.Text["write-tags"],
	GroupID: "repo",
	Run:     run_write_tags_cmd,
}

func init() {
	app.RepositoryDirFlag(&write_tags_cmd)
	root.RootCmd.AddCommand(&write_tags_cmd)
}

func run_write_tags_cmd(cmd *cobra.Command, args []string) {
	// use working directory as default repository location
	var params = repository.WriteTagsParams{
		Directory: app.RepositoryDir(cmd),
	}
	repository.WriteTags(&params)
}
