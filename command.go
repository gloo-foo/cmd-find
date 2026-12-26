// Package command provides find, which outputs the paths of a directory tree.
package command

import (
	"context"
	"math"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/spf13/afero"
)

const (
	// ErrName is the error of a run whose FindName is not a valid pattern.
	ErrName gloo.Error = "find: invalid name pattern"
	// ErrType is the error of a run whose FindType is not one of the constants.
	ErrType gloo.Error = "find: unknown type"
	// ErrMaxDepth is the error of a run whose FindMaxDepth is negative.
	ErrMaxDepth gloo.Error = "find: the maximum depth is negative"
)

// Find is a source of the paths of root and of everything below it, as GNU find is.
//
//   - F1: A path is the path of its directory, a separator and its name. The first path
//     is root as it was given.
//   - F2: A directory comes before its entries. The entries of one directory are in the
//     byte order of their names.
//   - F3: FindName (-name) selects the paths whose last name matches the pattern.
//     FindType (-type) selects one kind. FindMaxDepth (-maxdepth) selects the paths at
//     most that number of steps below root. A path must pass each of them.
//   - F4: A symbolic link is a path of its own, and find does not go through it.
//   - F5: A directory that find cannot read does not stop the run. Its error comes after
//     the last path.
//   - F6: A wrong option fails with ErrName, ErrType or ErrMaxDepth, and the run has no
//     paths.
func Find(root gloo.File, options ...Option) gloo.Source[[]byte] {
	return source{
		root:     root,
		settings: gloo.Configure(Settings{fs: afero.NewOsFs(), maxDepth: math.MaxInt}, options...),
	}
}

// source is the stream of one [Find] call. It is a value, so it can run again.
type source struct {
	root     gloo.File
	settings Settings
}

// Stream starts the walk.
func (s source) Stream(ctx context.Context) gloo.Stream[[]byte] {
	if err := s.settings.validate(); err != nil {
		return patterns.Fail[[]byte](err).Execute(ctx, gloo.StreamOf[[]byte]())
	}
	walk := gloo.Walk{Fs: s.settings.fs, Root: s.root, Descend: s.settings.isAboveLimit}
	return gloo.From(ctx, walk, patterns.FilterMap(func(entry gloo.Entry) ([]byte, bool, error) {
		return []byte(entry.Path), s.settings.selects(entry), nil
	}))
}
