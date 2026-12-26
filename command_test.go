package command_test

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"

	command "github.com/gloo-foo/cmd-find"
)

// run returns the paths and the errors of a source.
func run(t *testing.T, source gloo.Source[[]byte]) ([]string, []error) {
	t.Helper()
	var paths []string
	var errs []error
	for item := range source.Stream(t.Context()).Chan() {
		if item.Error != nil {
			errs = append(errs, item.Error)
			continue
		}
		paths = append(paths, string(item.Value))
	}
	return paths, errs
}

// tree returns a filesystem in memory.
func tree(t *testing.T) afero.Fs {
	t.Helper()
	memory := afero.NewMemMapFs()
	for _, file := range []string{"/r/b/z.go", "/r/b/c/y.go", "/r/a", "/r/b.x", "/r/.h", "/r/!"} {
		if err := afero.WriteFile(memory, file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return memory
}

func TestFind(t *testing.T) {
	memory := command.FindFs{Fs: tree(t)}
	for _, tt := range []struct {
		name    string
		root    gloo.File
		options []command.Option
		want    []string
	}{
		{name: "F1 F2 the tree", root: "/r", want: []string{"/r", "/r/!", "/r/.h", "/r/a", "/r/b", "/r/b/c", "/r/b/c/y.go", "/r/b/z.go", "/r/b.x"}},
		{name: "F1 a root with a separator", root: "/r/b/c/", want: []string{"/r/b/c/", "/r/b/c/y.go"}},
		{name: "F1 a file", root: "/r/a", want: []string{"/r/a"}},
		{name: "F3 a name", root: "/r", options: []command.Option{command.FindName("*.go")}, want: []string{"/r/b/c/y.go", "/r/b/z.go"}},
		{name: "F3 the name of the root", root: "/r/b/", options: []command.Option{command.FindName("b")}, want: []string{"/r/b/"}},
		{name: "F3 a set", root: "/r", options: []command.Option{command.FindName("[ac]")}, want: []string{"/r/a", "/r/b/c"}},
		{name: "F3 a set inverted with !", root: "/r", options: []command.Option{command.FindName("[!abr]")}, want: []string{"/r/!", "/r/b/c"}},
		{name: "F3 a set inverted with ^", root: "/r", options: []command.Option{command.FindName("[^abr]")}, want: []string{"/r/!", "/r/b/c"}},
		{name: "F3 a set with !", root: "/r", options: []command.Option{command.FindName("[a!]")}, want: []string{"/r/!", "/r/a"}},
		{name: "F3 a bracket in a set", root: "/r", options: []command.Option{command.FindName("[[!]")}, want: []string{"/r/!"}},
		{name: "F3 files", root: "/r", options: []command.Option{command.FindTypeFile}, want: []string{"/r/!", "/r/.h", "/r/a", "/r/b/c/y.go", "/r/b/z.go", "/r/b.x"}},
		{name: "F3 directories", root: "/r", options: []command.Option{command.FindTypeDir}, want: []string{"/r", "/r/b", "/r/b/c"}},
		{name: "F3 no depth", root: "/r", options: []command.Option{command.FindMaxDepth(0)}, want: []string{"/r"}},
		{name: "F3 a depth", root: "/r/b", options: []command.Option{command.FindMaxDepth(1)}, want: []string{"/r/b", "/r/b/c", "/r/b/z.go"}},
		{
			name: "F3 each filter", root: "/r",
			options: []command.Option{command.FindMaxDepth(2), command.FindTypeFile, command.FindName("*.go")},
			want:    []string{"/r/b/z.go"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := command.Find(tt.root, append(tt.options, memory)...)
			for range 2 { // a source can run again
				if got, errs := run(t, source); !slices.Equal(got, tt.want) || errs != nil {
					t.Errorf("got %q, %v, want %q", got, errs, tt.want)
				}
			}
		})
	}
}

func TestFind_EscapedBracket(t *testing.T) {
	memory := afero.NewMemMapFs()
	if err := errors.Join(memory.Mkdir("/[!a]", 0o700), memory.Mkdir("/[^a]", 0o700)); err != nil {
		t.Fatal(err)
	}
	got, errs := run(t, command.Find("/", command.FindFs{Fs: memory}, command.FindName(`\[!a]`)))
	if want := []string{"/[!a]"}; !slices.Equal(got, want) || errs != nil {
		t.Errorf("F3: got %q, %v, want %q", got, errs, want)
	}
}

func TestFind_WrongOptions(t *testing.T) {
	for _, tt := range []struct {
		want   error
		option command.Option
		name   string
	}{
		{name: "a name", option: command.FindName("a[b"), want: command.ErrName},
		{name: "a type", option: command.FindType("x"), want: command.ErrType},
		{name: "a depth", option: command.FindMaxDepth(-1), want: command.ErrMaxDepth},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, errs := run(t, command.Find("/r", command.FindFs{Fs: tree(t)}, tt.option))
			if got != nil || len(errs) != 1 || !errors.Is(errs[0], tt.want) {
				t.Errorf("F6: got %q, %v, want one %v", got, errs, tt.want)
			}
		})
	}
	if _, errs := run(t, command.Find("/r", command.FindName("["))); len(errs) != 1 ||
		!errors.Is(errs[0], path.ErrBadPattern) {
		t.Errorf("F6: got %v, want the cause path.ErrBadPattern", errs)
	}
}

func TestFind_Links(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := errors.Join(
		os.Mkdir("d", 0o700), os.WriteFile(filepath.Join("d", "f"), nil, 0o600), os.Symlink("d", "link"),
	); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name    string
		options []command.Option
		want    []string
	}{
		{name: "F4 the tree", want: []string{".", "./d", "./d/f", "./link"}},
		{name: "F3 links", options: []command.Option{command.FindTypeLink}, want: []string{"./link"}},
		{name: "F3 files", options: []command.Option{command.FindTypeFile}, want: []string{"./d/f"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, errs := run(t, command.Find(".", tt.options...)); !slices.Equal(got, tt.want) || errs != nil {
				t.Errorf("got %q, %v, want %q", got, errs, tt.want)
			}
		})
	}
}

// lockedFs fails to open one path.
type lockedFs struct {
	afero.Fs
	path string
}

func (l lockedFs) Open(name string) (afero.File, error) {
	if name == l.path {
		return nil, fs.ErrPermission
	}
	return l.Fs.Open(name)
}

func TestFind_Errors(t *testing.T) {
	got, errs := run(t, command.Find("/r/b", command.FindFs{Fs: lockedFs{Fs: tree(t), path: "/r/b/c"}}))
	if want := []string{"/r/b", "/r/b/c", "/r/b/z.go"}; !slices.Equal(got, want) {
		t.Errorf("F5: got %q, want %q", got, want)
	}
	if len(errs) != 1 || !errors.Is(errs[0], fs.ErrPermission) {
		t.Errorf("F5: got %v, want one fs.ErrPermission", errs)
	}
	if got, errs = run(t, command.Find("/none", command.FindFs{Fs: tree(t)})); got != nil || len(errs) != 1 ||
		!errors.Is(errs[0], fs.ErrNotExist) {
		t.Errorf("got %q, %v, want one fs.ErrNotExist", got, errs)
	}
}
