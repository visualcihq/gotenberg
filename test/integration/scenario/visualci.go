package scenario

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/cucumber/godog"
)

// VisualCI: when VISUALCI_OUT is set, every PDF a scenario receives is copied
// to VISUALCI_OUT/<feature>/<scenario>/, so that VisualCI can compare its pages
// with the last approved run. Scenario outlines number their rows; a retried
// scenario keeps its name.
var (
	visualciMu    sync.Mutex
	visualciNames = map[string]string{}
	visualciCount = map[string]int{}
)

func visualciName(sc *godog.Scenario) string {
	visualciMu.Lock()
	defer visualciMu.Unlock()
	if name, ok := visualciNames[sc.Id]; ok {
		return name
	}
	clean := func(v string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
				return r
			}
			return '-'
		}, v)
	}
	base := strings.TrimSuffix(filepath.Base(sc.Uri), ".feature") + "/" + clean(sc.Name)
	visualciCount[base]++
	name := base
	if n := visualciCount[base]; n > 1 {
		name = fmt.Sprintf("%s-%d", base, n)
	}
	visualciNames[sc.Id] = name
	return name
}

func (s *scenario) copyForVisualCI(sc *godog.Scenario) {
	out := os.Getenv("VISUALCI_OUT")
	if out == "" || s.workdir == "" {
		return
	}
	// A scenario can make several requests, each answered in a directory named
	// after its random trace: order the PDFs by when they were written, and
	// number the names that repeat.
	type pdf struct {
		path string
		mod  int64
	}
	var pdfs []pdf
	_ = filepath.Walk(s.workdir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.EqualFold(filepath.Ext(path), ".pdf") {
			pdfs = append(pdfs, pdf{path, info.ModTime().UnixNano()})
		}
		return nil
	})
	sort.SliceStable(pdfs, func(i, j int) bool { return pdfs[i].mod < pdfs[j].mod })
	dir := filepath.Join(out, visualciName(sc))
	seen := map[string]int{}
	for _, p := range pdfs {
		base := filepath.Base(p.path)
		seen[base]++
		name := base
		if n := seen[base]; n > 1 {
			name = fmt.Sprintf("%s-%d.pdf", strings.TrimSuffix(base, filepath.Ext(base)), n)
		}
		copyFile(p.path, filepath.Join(dir, name))
	}
}

func copyFile(from, to string) {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return
	}
	src, err := os.Open(from)
	if err != nil {
		return
	}
	defer src.Close()
	dst, err := os.Create(to)
	if err != nil {
		return
	}
	defer dst.Close()
	_, _ = io.Copy(dst, src)
}
