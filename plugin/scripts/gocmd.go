package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// goEnv is the environment for the go commands. GOWORK=off reads the
// module on its own, as CI and the people who import it see it.
// -mod=readonly keeps go from editing go.mod or go.sum, and ignores a
// vendor directory, which can't answer go list -m all.
func goEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GOWORK=") || strings.HasPrefix(kv, "GOFLAGS=") {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "GOWORK=off", "GOFLAGS=-mod=readonly")
}

func runGo(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = goEnv()
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("go %s failed in %s: %s", strings.Join(args, " "), dir, trimLines(msg, 6))
	}
	return out.Bytes(), nil
}

func trimLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = append(lines[:n], fmt.Sprintf("(%d more lines)", len(lines)-n))
	}
	return strings.Join(lines, "\n    ")
}

// collect runs the three go commands in a module directory. It returns
// the raw outputs so -save can write them as they are.
func collect(dir string) (edit, list, graph, gomod []byte, err error) {
	gomod, err = os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("no go.mod in %s: %v", dir, err)
	}
	if edit, err = runGo(dir, "mod", "edit", "-json"); err != nil {
		return
	}
	if list, err = runGo(dir, "list", "-m", "-json", "all"); err != nil {
		return
	}
	graph, err = runGo(dir, "mod", "graph")
	return
}

// manifestFile records the SHA-256 of each saved file. -load refuses a
// snapshot whose files don't match it, because a go mod graph or go list
// output cut at the end of a line still parses.
const manifestFile = "snapshot.json"

type manifest struct {
	Tool    string
	Version string
	Files   map[string]string
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func load(dir string) (edit, list, graph, gomod []byte, err error) {
	mb, err := os.ReadFile(filepath.Join(dir, manifestFile))
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("%s has no %s, so it wasn't saved by replacedrift -save, or is incomplete: %v", dir, manifestFile, err)
	}
	var man manifest
	if err := json.Unmarshal(mb, &man); err != nil || man.Tool != "replacedrift" || len(man.Files) == 0 {
		return nil, nil, nil, nil, fmt.Errorf("%s in %s isn't a replacedrift snapshot manifest", manifestFile, dir)
	}
	read := func(name string, required bool) ([]byte, error) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		want, listed := man.Files[name]
		if err != nil {
			if !required && !listed {
				return nil, nil
			}
			return nil, fmt.Errorf("can't read %s in the snapshot %s: %v", name, dir, err)
		}
		if !listed {
			return nil, fmt.Errorf("%s in the snapshot %s isn't in its %s", name, dir, manifestFile)
		}
		if digest(b) != want {
			return nil, fmt.Errorf("%s in the snapshot %s changed after it was saved (its SHA-256 doesn't match %s), so it may be cut off or edited", name, dir, manifestFile)
		}
		return b, nil
	}
	if edit, err = read(editFile, true); err != nil {
		return
	}
	if list, err = read(listFile, true); err != nil {
		return
	}
	if graph, err = read(graphFile, true); err != nil {
		return
	}
	gomod, err = read(gomodFile, false)
	return
}

func save(dir string, edit, list, graph, gomod []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	files := map[string][]byte{editFile: edit, listFile: list, graphFile: graph, gomodFile: gomod}
	man := manifest{Tool: "replacedrift", Version: version, Files: map[string]string{}}
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return err
		}
		man.Files[name] = digest(b)
	}
	mb, _ := json.MarshalIndent(man, "", "  ")
	return os.WriteFile(filepath.Join(dir, manifestFile), append(mb, '\n'), 0o644)
}

// findModules walks root for go.mod files, skipping vendor, testdata and
// hidden or underscore directories, which the go command ignores too.
func findModules(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if p != root && (name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "go.mod" {
			dirs = append(dirs, filepath.Dir(p))
		}
		return nil
	})
	sort.Strings(dirs)
	return dirs, err
}
