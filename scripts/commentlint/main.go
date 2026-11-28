package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

var roots = []string{"cmd", "internal", "scripts", "docs/examples", ".github"}

const baselinePath = "scripts/commentlint/baseline.txt"

type comment struct {
	Path string
	Line int
	Text string
}

func main() {
	list := flag.Bool("list", false, "print every comment as path:line: text")
	update := flag.Bool("update", false, "lower the baseline to current counts")
	flag.Parse()
	found, err := scan(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentlint:", err)
		os.Exit(2)
	}
	if *list {
		for _, c := range found {
			fmt.Printf("%s:%d: %s\n", c.Path, c.Line, c.Text)
		}
		fmt.Fprintf(os.Stderr, "commentlint: %d comment lines\n", len(found))
		return
	}
	baseline, err := readBaseline(baselinePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentlint:", err)
		os.Exit(2)
	}
	counts := count(found)
	if *update {
		if err := writeBaseline(baselinePath, lowered(baseline, counts)); err != nil {
			fmt.Fprintln(os.Stderr, "commentlint:", err)
			os.Exit(2)
		}
		counts = count(found)
		baseline, _ = readBaseline(baselinePath)
	}
	problems := check(baseline, counts, found)
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
	fmt.Println("commentlint: ok")
}

func scan(dir string) ([]comment, error) {
	found := []comment{}
	for _, root := range roots {
		err := filepath.WalkDir(filepath.Join(dir, root), func(path string, d os.DirEntry, err error) error {
			if errors.Is(err, os.ErrNotExist) {
				return filepath.SkipDir
			}
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if rel == baselinePath {
				return nil
			}
			var got []comment
			switch {
			case strings.HasSuffix(path, ".go"):
				got, err = goComments(path, rel)
			case hashStyle(path):
				got, err = hashComments(path, rel)
			case strings.HasSuffix(path, ".plist") || strings.HasSuffix(path, ".xml"):
				got, err = xmlComments(path, rel)
			}
			found = append(found, got...)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].Path != found[j].Path {
			return found[i].Path < found[j].Path
		}
		return found[i].Line < found[j].Line
	})
	return found, nil
}

func hashStyle(path string) bool {
	for _, ext := range []string{".sh", ".yml", ".yaml", ".crontab", ".toml"} {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}
	return false
}

func goComments(path, rel string) ([]comment, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	found := []comment{}
	for _, group := range file.Comments {
		for _, c := range group.List {
			if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "//line ") {
				continue
			}
			start := fset.Position(c.Pos()).Line
			for i, line := range strings.Split(c.Text, "\n") {
				found = append(found, comment{rel, start + i, strings.TrimSpace(line)})
			}
		}
	}
	return found, nil
}

func hashComments(path, rel string) ([]comment, error) {
	return lineComments(path, rel, func(n int, line string) bool {
		trimmed := strings.TrimSpace(line)
		return strings.HasPrefix(trimmed, "#") && !(n == 1 && strings.HasPrefix(trimmed, "#!"))
	})
}

func xmlComments(path, rel string) ([]comment, error) {
	inside := false
	return lineComments(path, rel, func(_ int, line string) bool {
		hit := inside || strings.Contains(line, "<!--")
		if strings.Contains(line, "<!--") {
			inside = true
		}
		if strings.Contains(line, "-->") {
			inside = false
		}
		return hit
	})
}

func lineComments(path, rel string, match func(int, string) bool) ([]comment, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	found := []comment{}
	scanner := bufio.NewScanner(f)
	for n := 1; scanner.Scan(); n++ {
		if match(n, scanner.Text()) {
			found = append(found, comment{rel, n, strings.TrimSpace(scanner.Text())})
		}
	}
	return found, scanner.Err()
}

func count(found []comment) map[string]int {
	counts := map[string]int{}
	for _, c := range found {
		counts[c.Path]++
	}
	return counts
}

func check(baseline, counts map[string]int, found []comment) []string {
	problems := []string{}
	paths := map[string]bool{}
	for p := range baseline {
		paths[p] = true
	}
	for p := range counts {
		paths[p] = true
	}
	sorted := make([]string, 0, len(paths))
	for p := range paths {
		sorted = append(sorted, p)
	}
	sort.Strings(sorted)
	for _, p := range sorted {
		have, allowed := counts[p], baseline[p]
		switch {
		case have > allowed:
			problems = append(problems, fmt.Sprintf("%s: %d comment lines, baseline allows %d. Comments are banned; record decisions in docs/adr instead:", p, have, allowed))
			for _, c := range found {
				if c.Path == p {
					problems = append(problems, fmt.Sprintf("  %s:%d: %s", c.Path, c.Line, c.Text))
				}
			}
		case have < allowed:
			problems = append(problems, fmt.Sprintf("%s: %d comment lines, baseline still allows %d. Run `go run ./scripts/commentlint -update` to ratchet it down.", p, have, allowed))
		}
	}
	return problems
}

func lowered(baseline, counts map[string]int) map[string]int {
	next := map[string]int{}
	for p, allowed := range baseline {
		if have := counts[p]; have > 0 {
			next[p] = min(have, allowed)
		}
	}
	return next
}

func readBaseline(path string) (map[string]int, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]int{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parseBaseline(f)
}

func parseBaseline(r io.Reader) (map[string]int, error) {
	baseline := map[string]int{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		path, n, ok := strings.Cut(line, " ")
		allowed, err := strconv.Atoi(strings.TrimSpace(n))
		if !ok || err != nil || allowed < 1 {
			return nil, fmt.Errorf("bad baseline line %q", line)
		}
		baseline[path] = allowed
	}
	return baseline, scanner.Err()
}

func writeBaseline(path string, baseline map[string]int) error {
	paths := make([]string, 0, len(baseline))
	for p := range baseline {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&b, "%s %d\n", p, baseline[p])
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}
