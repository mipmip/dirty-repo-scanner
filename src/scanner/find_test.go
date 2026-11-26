package scanner

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestSkip(t *testing.T) {
	tests := []struct {
		name     string
		needle   string
		haystack []string
		expected bool
	}{
		{
			name:     "full path match",
			needle:   "/home/user/node_modules",
			haystack: []string{"/home/user/node_modules"},
			expected: true,
		},
		{
			name:     "basename match",
			needle:   "/home/user/project/node_modules",
			haystack: []string{"node_modules"},
			expected: true,
		},
		{
			name:     "no match",
			needle:   "/home/user/project/src",
			haystack: []string{"vendor"},
			expected: false,
		},
		{
			name:     "basename glob match",
			needle:   "/home/user/project/.chatcms-state-vmtest",
			haystack: []string{".chatcms-state*"},
			expected: true,
		},
		{
			name:     "basename glob does not match sibling",
			needle:   "/home/user/project/.cache",
			haystack: []string{".chatcms-state*"},
			expected: false,
		},
		{
			name:     "absolute descendant match",
			needle:   "/home/user/projects/vendor/lib",
			haystack: []string{"/home/user/projects/vendor"},
			expected: true,
		},
		{
			name:     "absolute prefix needs path boundary",
			needle:   "/home/user/project",
			haystack: []string{"/home/user/proj"},
			expected: false,
		},
		{
			name:     "absolute path glob match",
			needle:   "/home/user/app/vendor",
			haystack: []string{"/home/user/*/vendor"},
			expected: true,
		},
		{
			name:     "absolute path glob does not cross separators",
			needle:   "/home/user/app/nested/vendor",
			haystack: []string{"/home/user/*/vendor"},
			expected: false,
		},
		{
			name:     "empty entry is ignored",
			needle:   "/home/user/project",
			haystack: []string{"", "/home/user/other"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := skip(tt.needle, tt.haystack)
			if got != tt.expected {
				t.Errorf("skip(%q, %v) = %v, want %v", tt.needle, tt.haystack, got, tt.expected)
			}
		})
	}
}

func makeRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func walkedRepos(t *testing.T, config *Config) []string {
	t.Helper()
	results := make(chan string, 100)
	if err := Walk(context.Background(), config, results, false); err != nil {
		t.Fatalf("Walk: %v", err)
	}
	got := []string{}
	for p := range results {
		got = append(got, p)
	}
	return got
}

func TestWalkExcludes(t *testing.T) {
	tests := []struct {
		name    string
		exclude func(root string) []string
		want    []string
	}{
		{
			name:    "basename glob prunes nested repos",
			exclude: func(string) []string { return []string{".chatcms-state*"} },
			want:    []string{"app"},
		},
		{
			name:    "absolute subtree prunes nested repos",
			exclude: func(root string) []string { return []string{filepath.Join(root, ".chatcms-state-vmtest")} },
			want:    []string{"app"},
		},
		{
			name:    "no exclude walks everything",
			exclude: func(string) []string { return nil },
			want:    []string{".chatcms-state-vmtest/sites/x/working-copy", "app"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			makeRepo(t, filepath.Join(root, "app"))
			makeRepo(t, filepath.Join(root, ".chatcms-state-vmtest", "sites", "x", "working-copy"))

			config := &Config{}
			config.ScanDirs.Include = []string{root}
			config.ScanDirs.Exclude = tt.exclude(root)

			got := walkedRepos(t, config)
			for i := range got {
				rel, err := filepath.Rel(root, got[i])
				if err != nil {
					t.Fatal(err)
				}
				got[i] = filepath.ToSlash(rel)
			}
			sort.Strings(got)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("walked repos = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWalkMissingGlobParent(t *testing.T) {
	config := &Config{}
	config.ScanDirs.Include = []string{filepath.Join(t.TempDir(), "missing", "*")}

	t.Run("ignored", func(t *testing.T) {
		err := Walk(context.Background(), config, make(chan string, 1), true)
		if err != nil {
			t.Errorf("Walk = %v, want nil when errors are ignored", err)
		}
	})

	t.Run("returned", func(t *testing.T) {
		err := Walk(context.Background(), config, make(chan string, 1), false)
		if err == nil {
			t.Error("Walk = nil, want error for missing glob parent")
		}
	})
}
