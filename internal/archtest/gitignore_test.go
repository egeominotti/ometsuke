package archtest

import (
	"bufio"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// ignoreRule is one pattern of a .gitignore file, relative to dir, the
// slash-separated directory that holds the file ("" for the root).
type ignoreRule struct {
	dir      string
	pattern  string
	anchored bool // the pattern has a slash, so it matches from dir only
	dirOnly  bool // the pattern ended in a slash
}

// matches reports whether the rule ignores rel, a slash-separated path from
// the root.
func (r ignoreRule) matches(rel string, isDir bool) bool {
	if r.dirOnly && !isDir {
		return false
	}
	sub := rel
	if r.dir != "" {
		if !strings.HasPrefix(rel, r.dir+"/") {
			return false
		}
		sub = strings.TrimPrefix(rel, r.dir+"/")
	}
	if r.anchored {
		ok, _ := path.Match(r.pattern, sub)
		return ok
	}
	ok, _ := path.Match(r.pattern, path.Base(sub))
	return ok
}

// readIgnore parses the .gitignore of dir, if any. It knows the forms this
// repository uses (comments, blank lines, globs, a leading or inner slash
// that anchors, a trailing slash for directories); a negation (!) or ** is
// not supported and the line is skipped.
func readIgnore(root, dir string) ([]ignoreRule, error) {
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(dir), ".gitignore"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rules []ignoreRule
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") || strings.Contains(line, "**") {
			continue
		}
		r := ignoreRule{dir: dir, dirOnly: strings.HasSuffix(line, "/")}
		line = strings.TrimSuffix(line, "/")
		r.anchored = strings.Contains(line, "/")
		r.pattern = strings.TrimPrefix(line, "/")
		rules = append(rules, r)
	}
	return rules, sc.Err()
}

// walkFiles lists the files under root that git would track, without git:
// it skips the directories of skipDirs, any entry named .git (the directory
// of a repository, or the file that points a worktree or a submodule to
// one), and what the .gitignore files on the way exclude. Symbolic links are
// listed, not followed, as git does.
func walkFiles(root string) ([]string, error) {
	var files []string
	rules := map[string][]ignoreRule{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Name() == ".git" && rel != "." {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == "." {
			rules[""], err = readIgnore(root, "")
			return err
		}
		parent := path.Dir(rel)
		if parent == "." {
			parent = ""
		}
		// The rules of every directory from the parent up to the root, whose
		// key is "" (path.Dir gives "." for a top-level directory).
		active := slices.Clone(rules[""])
		for dir := parent; dir != "" && dir != "."; dir = path.Dir(dir) {
			active = append(active, rules[dir]...)
		}
		ignored := slices.ContainsFunc(active, func(r ignoreRule) bool { return r.matches(rel, d.IsDir()) })
		switch {
		case d.IsDir() && (ignored || slices.Contains(skipDirs, d.Name())):
			return filepath.SkipDir
		case d.IsDir():
			rules[rel], err = readIgnore(root, rel)
			return err
		case !ignored:
			files = append(files, rel)
		}
		return nil
	})
	return files, err
}
