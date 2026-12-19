package cmd

import (
	"os"

	_ "github.com/faws-vcs/faws/faws/cmd/id/create"
	_ "github.com/faws-vcs/faws/faws/cmd/id/ls"
	_ "github.com/faws-vcs/faws/faws/cmd/id/rm"
	_ "github.com/faws-vcs/faws/faws/cmd/id/set"

	_ "github.com/faws-vcs/faws/faws/cmd/add"
	_ "github.com/faws-vcs/faws/faws/cmd/cat-file"
	_ "github.com/faws-vcs/faws/faws/cmd/checkout"
	_ "github.com/faws-vcs/faws/faws/cmd/chmod"
	_ "github.com/faws-vcs/faws/faws/cmd/clone"
	_ "github.com/faws-vcs/faws/faws/cmd/commit"
	_ "github.com/faws-vcs/faws/faws/cmd/commit-tree"
	_ "github.com/faws-vcs/faws/faws/cmd/fsck"
	_ "github.com/faws-vcs/faws/faws/cmd/init"
	_ "github.com/faws-vcs/faws/faws/cmd/inspect-file"
	_ "github.com/faws-vcs/faws/faws/cmd/log"
	_ "github.com/faws-vcs/faws/faws/cmd/ls-tree"
	_ "github.com/faws-vcs/faws/faws/cmd/mass-revise"
	_ "github.com/faws-vcs/faws/faws/cmd/pack"
	_ "github.com/faws-vcs/faws/faws/cmd/prune"
	_ "github.com/faws-vcs/faws/faws/cmd/publish"
	_ "github.com/faws-vcs/faws/faws/cmd/pull"
	_ "github.com/faws-vcs/faws/faws/cmd/repack"
	_ "github.com/faws-vcs/faws/faws/cmd/reset"
	_ "github.com/faws-vcs/faws/faws/cmd/rm"
	_ "github.com/faws-vcs/faws/faws/cmd/seed"
	_ "github.com/faws-vcs/faws/faws/cmd/status"
	_ "github.com/faws-vcs/faws/faws/cmd/tag"
	_ "github.com/faws-vcs/faws/faws/cmd/tracker"
	_ "github.com/faws-vcs/faws/faws/cmd/write-tree"

	_ "github.com/faws-vcs/faws/faws/cmd/read-archive"
	_ "github.com/faws-vcs/faws/faws/cmd/write-archive"

	_ "github.com/faws-vcs/faws/faws/cmd/read-tags"
	_ "github.com/faws-vcs/faws/faws/cmd/write-tags"

	_ "github.com/faws-vcs/faws/faws/cmd/version"

	"github.com/faws-vcs/faws/faws/cmd/root"
)

func Execute() {
	err := root.RootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
