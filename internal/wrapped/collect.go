// Thin, shell-free wrappers around the git binary, and reading raw facts out of one repository.
// Mirrors src/git.js and src/collect.js. Nothing here leaves the machine.
package wrapped

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode/utf8"
)

var gitBase = []string{"-c", "core.quotepath=off", "-c", "i18n.logOutputEncoding=UTF-8", "--no-pager"}

func gitEnv() []string {
	return append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0", // never hang waiting for credentials
		"GIT_PAGER=cat",
		"GIT_OPTIONAL_LOCKS=0", // read-only: don't touch the index
	)
}

// toValidUTF8 decodes like Node does: every invalid byte becomes U+FFFD.
func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteRune(utf8.RuneError)
		} else {
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

func runGit(cwd string, args ...string) (string, error) {
	cmd := exec.Command("git", append(append([]string{"-C", cwd}, gitBase...), args...)...)
	cmd.Env = gitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s failed in %s: %s", args[0], cwd, msg)
	}
	return toValidUTF8(stdout.String()), nil
}

// gitLines streams a git command line by line (for big logs). Like Node's readline,
// it treats \n, \r\n and a lone \r as line breaks.
func gitLines(cwd string, args []string, onLine func(string)) error {
	cmd := exec.Command("git", append(append([]string{"-C", cwd}, gitBase...), args...)...)
	cmd.Env = gitEnv()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	r := bufio.NewReaderSize(out, 1<<16)
	for {
		line, readErr := r.ReadString('\n')
		if line != "" {
			line = strings.TrimSuffix(line, "\n")
			for _, part := range strings.Split(line, "\r") {
				onLine(toValidUTF8(part))
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return readErr
		}
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("git %s failed in %s: %s", args[0], cwd, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func isGitRepo(dir string) bool {
	out, err := runGit(dir, "rev-parse", "--git-dir")
	return err == nil && strings.TrimSpace(out) != ""
}

func cloneBare(url, dest string) error {
	cmd := exec.Command("git", "clone", "--bare", "--quiet", "--", url, dest)
	cmd.Env = gitEnv()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("Could not clone %s: %s", url, msg)
	}
	return nil
}

// ── collect ─────────────────────────────────────────────────────────────────

const (
	rs = "\x1e"
	us = "\x1f"
)

type FileChange struct {
	Path    string
	Added   int
	Deleted int
	Binary  bool
}

type Commit struct {
	Hash    string
	Parents int
	Name    string
	Email   string
	Date    string
	Subject string
	Files   []FileChange
	repo    string
}

type Identity struct{ Name, Email string }

type Branch struct{ Name, LastCommit string }

type Repo struct {
	Name            string
	Commits         []*Commit
	PriorIdentities []Identity
	Branches        []Branch
	Tags            []string
}

func refArgs(branches []string) []string {
	if len(branches) > 0 {
		return branches
	}
	return []string{"--branches", "--remotes", "--tags", "HEAD"}
}

// jsNumber mimics Number(s) || 0 for numstat counts.
func jsNumber(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}

func collectRepo(dir string, year int, branches []string) (*Repo, error) {
	ys := strconv.Itoa(year)
	start := fmt.Sprintf("%d-01-01T00:00:00", year)
	// Committer date may lag author date (rebases, cherry-picks): scan wider, filter by author date later.
	since := fmt.Sprintf("%d-12-01T00:00:00", year-1)
	until := fmt.Sprintf("%d-03-01T00:00:00", year+1)
	refs := refArgs(branches)

	repo := &Repo{}
	var cur *Commit
	args := []string{"log"}
	args = append(args, refs...)
	args = append(args, "--since="+since, "--until="+until, "--date-order", "-M", "--numstat",
		"--format="+rs+"%H"+us+"%P"+us+"%aN"+us+"%aE"+us+"%aI"+us+"%s", "--")
	err := gitLines(dir, args, func(line string) {
		if strings.HasPrefix(line, rs) {
			f := strings.Split(line[1:], us)
			for len(f) < 6 {
				f = append(f, "")
			}
			parents := 0
			if f[1] != "" {
				parents = len(strings.Split(f[1], " "))
			}
			cur = &Commit{Hash: f[0], Parents: parents, Name: f[2], Email: f[3], Date: f[4], Subject: f[5]}
			if len(f[4]) >= 4 && f[4][:4] == ys {
				repo.Commits = append(repo.Commits, cur)
			}
			return
		}
		if cur == nil || line == "" {
			return
		}
		t1 := strings.IndexByte(line, '\t')
		if t1 < 0 {
			return
		}
		t2 := strings.IndexByte(line[t1+1:], '\t')
		if t2 < 0 {
			return
		}
		t2 += t1 + 1
		a, d := line[:t1], line[t1+1:t2]
		binary := a == "-" || d == "-"
		fc := FileChange{Path: resolveRenamedPath(line[t2+1:]), Binary: binary}
		if !binary {
			fc.Added, fc.Deleted = jsNumber(a), jsNumber(d)
		}
		cur.Files = append(cur.Files, fc)
	})
	if err != nil {
		return nil, err
	}

	priorArgs := append(append([]string{"log"}, refs...), "--before="+start, "--format=%aN"+us+"%aE", "--")
	priorRaw, _ := runGit(dir, priorArgs...)
	seen := map[string]bool{}
	for _, l := range strings.Split(priorRaw, "\n") {
		if l == "" || seen[l] {
			continue
		}
		seen[l] = true
		p := strings.SplitN(l, us, 3)
		id := Identity{Name: p[0]}
		if len(p) > 1 {
			id.Email = p[1]
		}
		repo.PriorIdentities = append(repo.PriorIdentities, id)
	}

	refsRaw, _ := runGit(dir, "for-each-ref", "--format=%(refname)"+us+"%(committerdate:iso-strict)", "refs/heads", "refs/remotes")
	var order []string
	latest := map[string]string{}
	for _, l := range strings.Split(refsRaw, "\n") {
		if l == "" {
			continue
		}
		p := strings.SplitN(l, us, 3)
		ref, date := p[0], ""
		if len(p) > 1 {
			date = p[1]
		}
		var name string
		if strings.HasPrefix(ref, "refs/heads/") {
			name = ref[len("refs/heads/"):]
		} else if strings.HasPrefix(ref, "refs/remotes/") {
			parts := strings.Split(ref[len("refs/remotes/"):], "/")
			name = strings.Join(parts[1:], "/")
		}
		if name == "" || name == "HEAD" {
			continue
		}
		prev, ok := latest[name]
		if !ok {
			order = append(order, name)
		}
		if !ok || prev < date {
			latest[name] = date
		}
	}
	for _, n := range order {
		repo.Branches = append(repo.Branches, Branch{Name: n, LastCommit: latest[n]})
	}

	tagsRaw, _ := runGit(dir, "for-each-ref", "--format=%(creatordate:iso-strict)", "refs/tags")
	for _, d := range strings.Split(tagsRaw, "\n") {
		if len(d) >= 4 && d[:4] == ys {
			repo.Tags = append(repo.Tags, d)
		}
	}
	return repo, nil
}
