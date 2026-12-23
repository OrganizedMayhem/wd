package cmd

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// FuzzStorePutRoundTrip checks that any point Put accepts can be loaded back
// unchanged, alongside the points already in the config.
func FuzzStorePutRoundTrip(f *testing.F) {
	f.Add("project", "/srv/project")
	f.Add("windows", `C:\workspace`)
	f.Add("home", "~/project")
	f.Add("spaces in name", "/path with spaces/and:colon")
	f.Add("", "/empty-name")
	f.Add("empty-path", "")
	f.Add("co:lon", "/srv")
	f.Add("newline-path", "/srv/a\nb")
	f.Add("newline\nname", "/srv")
	f.Add("carriage-return", "/srv/a\r")
	f.Add("invalid-utf8", "/srv/\xff")
	f.Add("long", "/"+strings.Repeat("a", 70_000))

	f.Fuzz(func(t *testing.T, name, path string) {
		store := Store{path: filepath.Join(t.TempDir(), ".warprc")}
		existing := WarpPoint{Name: "existing", Path: "/existing"}
		if err := store.Save([]WarpPoint{existing}); err != nil {
			t.Fatal(err)
		}

		want := []WarpPoint{existing}
		if err := store.Put(name, path); err == nil {
			added := WarpPoint{Name: name, Path: path}
			if name == existing.Name {
				want = []WarpPoint{added}
			} else {
				want = append(want, added)
			}
		}

		got, err := store.Load()
		if err != nil {
			t.Fatalf("Load() after Put(%q, %q): %v", name, path, err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("points after Put(%q, %q) = %q, want %q", name, path, got, want)
		}
	})
}

// FuzzStoreLoad checks that arbitrary config contents never panic, and that
// saving whatever loads successfully preserves it.
func FuzzStoreLoad(f *testing.F) {
	f.Add("alpha:/srv/alpha\nbeta:~/beta\n")
	f.Add("alpha:/first\nalpha:/second\n")
	f.Add("crlf:/srv\r\n\r\nother:/other\r\n")
	f.Add("repeated-cr:/srv\r\r\n")
	f.Add("no-trailing-newline:/srv")
	f.Add("malformed\n")
	f.Add("\n\n")
	f.Add("long:/" + strings.Repeat("a", 70_000) + "\n")

	f.Fuzz(func(t *testing.T, contents string) {
		store := Store{path: filepath.Join(t.TempDir(), ".warprc")}
		if err := os.WriteFile(store.path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		want, err := store.Load()
		if err != nil {
			return
		}
		if err := store.Save(want); err != nil {
			t.Fatal(err)
		}
		got, err := store.Load()
		if err != nil {
			t.Fatalf("Load() after saving %q: %v", want, err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("points after save = %q, want %q", got, want)
		}
	})
}

func TestStoreRejectsLineBreaks(t *testing.T) {
	store := Store{path: filepath.Join(t.TempDir(), ".warprc")}
	for _, point := range []WarpPoint{
		{Name: "a\nb", Path: "/srv"},
		{Name: "a\rb", Path: "/srv"},
		{Name: "a", Path: "/srv/a\nb"},
		{Name: "a", Path: "/srv/a\r"},
	} {
		if err := store.Put(point.Name, point.Path); err == nil || !strings.Contains(err.Error(), "line breaks") {
			t.Errorf("Put(%q, %q) error = %v, want line breaks error", point.Name, point.Path, err)
		}
	}
	if _, err := os.Stat(store.path); !os.IsNotExist(err) {
		t.Errorf("rejected points created a config: %v", err)
	}
}

func TestStoreLoadsLongLines(t *testing.T) {
	store := Store{path: filepath.Join(t.TempDir(), ".warprc")}
	want := []WarpPoint{{Name: "long", Path: "/" + strings.Repeat("a", 70_000)}}
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Error("long path changed after saving and loading")
	}
}
