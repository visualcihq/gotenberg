package scenario

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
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
	dir := filepath.Join(out, visualciName(sc))
	_ = filepath.Walk(s.workdir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.EqualFold(filepath.Ext(path), ".pdf") {
			return nil
		}
		dst := filepath.Join(dir, filepath.Base(path))
		if errMk := os.MkdirAll(dir, 0o755); errMk != nil {
			return nil
		}
		src, errOpen := os.Open(path)
		if errOpen != nil {
			return nil
		}
		defer src.Close()
		f, errCreate := os.Create(dst)
		if errCreate != nil {
			return nil
		}
		defer f.Close()
		_, _ = io.Copy(f, src)
		return nil
	})
}
