package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	docFence   = regexp.MustCompile("(?ms)^[ \t]*```.*?^[ \t]*```[ \t]*$")
	docLink    = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	docHeading = regexp.MustCompile(`(?m)^#{1,6} (.*)$`)
	docLabel   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	docNotSlug = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
)

// anchors gives the anchors of a page, as GitHub writes them.
func anchors(page string) []string {
	var all []string

	seen := map[string]int{}

	for _, m := range docHeading.FindAllStringSubmatch(docFence.ReplaceAllString(page, ""), -1) {
		s := strings.ToLower(strings.TrimSpace(docLabel.ReplaceAllString(m[1], "$1")))
		s = strings.ReplaceAll(docNotSlug.ReplaceAllString(s, ""), " ", "-")

		if n := seen[s]; n > 0 {
			all = append(all, s+"-"+string(rune('0'+n)))
		} else {
			all = append(all, s)
		}

		seen[s]++
	}

	return all
}

// The documentation stays easy to walk: each link and anchor resolves, each page
// is at most 3 links from docs/README.md, and no page grows without limit.
func TestDocs(t *testing.T) {
	const root, maxLinks, maxWords = "../..", 3, 3000

	pages := map[string]string{}
	add := func(name string) {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}

		pages[name] = string(b)
	}

	err := filepath.WalkDir(filepath.Join(root, "docs"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() && (d.Name() == "experimentations" || d.Name() == "superpowers") {
			return filepath.SkipDir
		}

		if strings.HasSuffix(path, ".md") {
			name, err := filepath.Rel(root, path)
			add(filepath.ToSlash(name))

			return err
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	docs := make([]string, 0, len(pages))
	for name := range pages {
		docs = append(docs, name)
	}

	add("README.md")
	add("CONTRIBUTING.md")

	links := func(name string) []string {
		var to []string

		for _, m := range docLink.FindAllStringSubmatch(docFence.ReplaceAllString(pages[name], ""), -1) {
			if strings.Contains(m[1], ":") {
				continue
			}

			path, anchor, _ := strings.Cut(m[1], "#")
			target := name

			if path != "" {
				target = filepath.ToSlash(filepath.Join(filepath.Dir(name), path))
			}

			if _, err := os.Stat(filepath.Join(root, target)); err != nil {
				t.Errorf("%s: broken link %s", name, m[1])

				continue
			}

			if anchor != "" && strings.HasSuffix(target, ".md") {
				page, known := pages[target]
				if !known {
					b, _ := os.ReadFile(filepath.Join(root, target))
					page = string(b)
				}

				if !slices.Contains(anchors(page), anchor) {
					t.Errorf("%s: broken anchor %s", name, m[1])
				}
			}

			to = append(to, target)
		}

		return to
	}

	for name := range pages {
		links(name)
	}

	depth := map[string]int{"docs/README.md": 0}

	for queue := []string{"docs/README.md"}; len(queue) > 0; queue = queue[1:] {
		from := queue[0]
		if depth[from] == maxLinks || !slices.Contains(docs, from) {
			continue
		}

		for _, to := range links(from) {
			if _, ok := depth[to]; !ok {
				depth[to] = depth[from] + 1
				queue = append(queue, to)
			}
		}
	}

	for _, name := range docs {
		// A "Moved" page serves the addresses that released CLIs print: no link goes to it.
		if _, ok := depth[name]; !ok && !strings.HasPrefix(pages[name], "# Moved\n") {
			t.Errorf("%s: more than %d links from docs/README.md", name, maxLinks)
		}

		if n := len(strings.Fields(pages[name])); n > maxWords {
			t.Errorf("%s: %d words, the maximum is %d: split the page", name, n, maxWords)
		}
	}
}
