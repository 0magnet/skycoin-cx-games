// Command cxmigrate rewrites CX source written for the 2021 compiler so it
// compiles with the current one, and lists what it cannot fix.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func collect(roots []string) (map[string]string, error) {
	files := map[string]string{}
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files[root] = filepath.Base(root)
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".cx") {
				rel, _ := filepath.Rel(root, path)
				files[path] = rel
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

func migrate(sources map[string][]byte) (map[string][]byte, []finding) {
	cur := map[string][]byte{}
	nbsp := []byte("\u00a0")
	for k, v := range sources {
		cur[k] = bytes.ReplaceAll(v, nbsp, []byte(" "))
	}
	paths := make([]string, 0, len(cur))
	for k := range cur {
		paths = append(paths, k)
	}
	sort.Strings(paths)
	build := func() *project {
		p := &project{pkgs: map[string]*pkgInfo{}}
		for _, path := range paths {
			p.files = append(p.files, parseFile(p, path, cur[path]))
		}
		return p
	}
	for round := 0; round < 8; round++ {
		p := build()
		changed := false
		for _, f := range p.files {
			if out, n := applyEdits(f.src, pass(p, f)); n > 0 {
				cur[f.path] = out
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	p := build()
	for _, f := range p.files {
		if out, n := applyEdits(f.src, globalEdits(p, f)); n > 0 {
			cur[f.path] = out
		}
	}
	p = build()
	var found []finding
	for _, f := range p.files {
		found = append(found, findings(p, f)...)
	}
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].file != found[j].file {
			return found[i].file < found[j].file
		}
		return found[i].line < found[j].line
	})
	return cur, found
}

func main() {
	write := flag.Bool("w", false, "write the result over the source files")
	outDir := flag.String("o", "", "write the result under this directory, keeping the relative paths")
	check := flag.String("check", "", "path of a cx binary, run it with --ast on the result and print its errors")
	enable := flag.String("enable", "graphics", "libraries passed to --enable when checking")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: cxmigrate [-w | -o dir] [-check cx] file-or-directory...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 || (*write && *outDir != "") {
		flag.Usage()
		os.Exit(2)
	}
	names, err := collect(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, "cxmigrate:", err)
		os.Exit(1)
	}
	sources := map[string][]byte{}
	for path := range names {
		b, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "cxmigrate:", err)
			os.Exit(1)
		}
		sources[path] = b
	}
	result, found := migrate(sources)
	var paths []string
	for p := range result {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var written []string
	for _, path := range paths {
		changed := string(result[path]) != string(sources[path])
		dest := ""
		switch {
		case *write:
			dest = path
		case *outDir != "":
			dest = filepath.Join(*outDir, names[path])
		}
		if dest != "" && (changed || dest != path) {
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err == nil {
				err = os.WriteFile(dest, result[path], 0o644)
			}
			written = append(written, dest)
		}
		if changed {
			fmt.Printf("migrated %s\n", path)
		}
	}
	for _, f := range found {
		fmt.Println("manual:", f)
	}
	if *check != "" && (*write || *outDir != "") {
		args := []string{"--ast", "--enable=" + *enable}
		for _, path := range paths {
			if *write {
				args = append(args, path)
			} else {
				args = append(args, filepath.Join(*outDir, names[path]))
			}
		}
		out, _ := exec.Command(*check, args...).CombinedOutput()
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "error:") {
				fmt.Println("compile:", line)
			}
		}
	}
}
