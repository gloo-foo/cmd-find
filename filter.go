package command

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	gloo "github.com/gloo-foo/framework"
)

// validate returns the error of the first wrong option.
func (s Settings) validate() error {
	if _, err := path.Match(string(s.name), ""); err != nil {
		return ErrName.With(err, "pattern", string(s.name))
	}
	if s.maxDepth < 0 {
		return ErrMaxDepth.With(nil, "depth", int(s.maxDepth))
	}
	return s.kind.validate()
}

// validate returns ErrType if t is not one of the constants.
func (t FindType) validate() error {
	switch t {
	case findTypeAny, FindTypeFile, FindTypeDir, FindTypeLink:
		return nil
	default:
		return ErrType.With(nil, "type", string(t))
	}
}

// isAboveLimit reports whether the entries of a directory are within the depth.
func (s Settings) isAboveLimit(entry gloo.Entry) bool { return entry.Depth < gloo.Depth(s.maxDepth) }

// selects reports whether the entry passes the filters.
func (s Settings) selects(entry gloo.Entry) bool {
	return s.kind.matches(entry.Info.Mode()) && s.name.matches(entry.Info)
}

// matches reports whether a path with this mode is of the kind t.
func (t FindType) matches(mode fs.FileMode) bool {
	switch t {
	case FindTypeFile:
		return mode.IsRegular()
	case FindTypeDir:
		return mode.IsDir()
	case FindTypeLink:
		return mode.Type() == fs.ModeSymlink
	case findTypeAny:
	}
	return true
}

// matches reports whether the name matches the pattern. An empty pattern matches each
// name.
func (n FindName) matches(info fs.FileInfo) bool {
	isMatch, err := path.Match(string(n), info.Name())
	return n == "" || err == nil && isMatch
}

// translated returns n in the syntax of path.Match, where "^" inverts a set and "!"
// does not.
func (n FindName) translated() FindName {
	parts := regexp.MustCompile(`(?s)\\.|\[(\\.|[^\\\]])*`)
	return FindName(parts.ReplaceAllStringFunc(string(n), func(part string) string {
		if set, isInverted := strings.CutPrefix(part, "[!"); isInverted {
			return "[^" + set
		}
		return part
	}))
}
