package main

import (
	"bytes"
	_ "embed" // font-face template
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/faetools/cgtools"
	"github.com/samber/lo"
	"github.com/spf13/afero"
	"golang.org/x/sync/errgroup"
	"gopkg.in/yaml.v3"
)

var (
	//go:embed font-face.tpl
	fontFaceTplRaw string
	fontFaceTpl    = template.Must(template.New("").Parse(fontFaceTplRaw))

	subsetsWithUnicodeRange = map[string]string{
		"cyrillic":     "U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116",
		"cyrillic-ext": "U+0460-052F, U+1C80-1C88, U+20B4, U+2DE0-2DFF, U+A640-A69F, U+FE2E-FE2F",
		"greek":        "U+0370-03FF",
		"greek-ext":    "U+1F00-1FFF",
		"latin":        "U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+2000-206F, U+2074, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD",
		"latin-ext":    "U+0100-024F, U+0259, U+1E00-1EFF, U+2020, U+20A0-20AB, U+20AD-20CF, U+2113, U+2C60-2C7F, U+A720-A7FF",
		"vietnamese":   "U+0102-0103, U+0110-0111, U+0128-0129, U+0168-0169, U+01A0-01A1, U+01AF-01B0, U+1EA0-1EF9, U+20AB",
	}
)

func main() {
	os.Chdir("..") // TODO for testing

	if err := NewModuleUpdater(afero.NewOsFs()).Update(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("done")
}

type ModuleUpdater struct {
	fs  afero.Fs
	gen *cgtools.Generator
	eg  *errgroup.Group
}

func NewModuleUpdater(fs afero.Fs) *ModuleUpdater {
	return &ModuleUpdater{
		fs:  fs,
		gen: cgtools.NewGenerator(fs),
		eg:  &errgroup.Group{},
	}
}

func (u *ModuleUpdater) Update() error {
	data, err := afero.ReadFile(u.fs, "info.yaml")
	if err != nil {
		return err
	}

	info := &info{}
	if yaml.Unmarshal(data, info); err != nil {
		return err
	}

	fontName := strings.TrimPrefix(info.Name, "font-google-")

	b := &bytes.Buffer{}

	// initialize subsets the site needs
	b.WriteString(
		`{{ $subsets := site.Params.FontSubsets | default (slice "latin") }}

`)

	subsets := lo.Keys(subsetsWithUnicodeRange)
	sort.Strings(subsets)

	for _, subset := range subsets {
		if err := u.writeSubset(b, fontName, subset, subsetsWithUnicodeRange[subset]); err != nil {
			return err
		}
	}

	if err := u.gen.WriteBytes(fmt.Sprintf("assets/css/%s.css.tpl", info.Name),
		b.Bytes(), cgtools.SkipFormat); err != nil {
		return err
	}

	return u.eg.Wait()
}

func (u *ModuleUpdater) writeSubset(b *bytes.Buffer, fontName, subset, unicodeRange string) error {
	resp, err := http.Get(fmt.Sprintf(
		"https://gwfh.mranftl.com/api/fonts/%s?subsets=%s", fontName, subset))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("invalid response %s", resp.Status)
	}

	font := &GoogleWebfont{}
	if err := json.NewDecoder(resp.Body).Decode(font); err != nil {
		return err
	}

	fmt.Fprintf(b,
		`{{ if in $subsets %q }}

`, subset)

	for _, v := range font.Variants {
		if err := u.writeVariant(b, font, v, unicodeRange); err != nil {
			return err
		}
	}

	b.WriteString(`{{ end }}

`)

	return nil
}

func (u *ModuleUpdater) writeVariant(
	b *bytes.Buffer, font *GoogleWebfont, v *Variant, unicodeRange string,
) error {
	name := strings.Join([]string{
		font.ID, font.Version, font.StoreID, v.ID,
	}, "-")

	// download all fonts
	for ext, url := range map[string]string{
		".eot":   v.Eot,
		".woff2": v.Woff2,
		".woff":  v.Woff,
		".ttf":   v.TTF,
		".svg":   v.SVG, // TODO consider minifying
	} {
		ext, url := ext, url
		u.eg.Go(func() error { return u.downloadFont(url, name+ext) })
	}

	return fontFaceTpl.Execute(b, map[string]any{
		"Font":         font,
		"Variant":      v,
		"UnicodeRange": unicodeRange,
	})
}

func (u *ModuleUpdater) downloadFont(url, fileName string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading %s - invalid response %s to %s",
			fileName,
			resp.Status, url)
	}

	if err := u.gen.Write(filepath.Join("assets", "fonts", fileName),
		resp.Body, cgtools.SkipFormat); err != nil {
		return err
	}

	return nil
}
