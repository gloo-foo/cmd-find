package command

import (
	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"
)

// Option is one setting of [Find]. The options are [FindName], [FindType],
// [FindMaxDepth] and [FindFs].
type Option = gloo.Option[Settings]

// FindName is the pattern of the last name of a path (-name), in the syntax of
// [path.Match]. As in a shell, "[!a]" is the same as "[^a]". Default: each name.
type FindName string

// FindType is a kind of path (-type). Default: each kind.
type FindType string

const (
	// FindTypeFile selects regular files.
	FindTypeFile FindType = "f"
	// FindTypeDir selects directories.
	FindTypeDir FindType = "d"
	// FindTypeLink selects symbolic links.
	FindTypeLink FindType = "l"
	// findTypeAny is the default.
	findTypeAny FindType = ""
)

// FindMaxDepth is the largest number of steps below the root (-maxdepth). The root has
// the depth 0. Default: no limit.
type FindMaxDepth gloo.Depth

// FindFs is the filesystem of the tree. Default: the one of the operating system.
type FindFs struct{ Fs afero.Fs }

// Settings is what the options of one [Find] call select.
type Settings struct {
	fs       afero.Fs
	name     FindName
	kind     FindType
	maxDepth FindMaxDepth
}

// Configure sets the pattern of the names.
func (v FindName) Configure(s Settings) Settings { s.name = v.translated(); return s }

// Configure sets the kind of the paths.
func (v FindType) Configure(s Settings) Settings { s.kind = v; return s }

// Configure sets the largest depth.
func (v FindMaxDepth) Configure(s Settings) Settings { s.maxDepth = v; return s }

// Configure sets the filesystem.
func (v FindFs) Configure(s Settings) Settings { s.fs = v.Fs; return s }
