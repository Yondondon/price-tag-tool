package labels

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/pdfcpu/pdfcpu/pkg/font"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

//go:embed fonts/*.ttf
var fontFiles embed.FS

// fontNames lists the fonts of a style by priority: the second one, Japanese,
// covers characters missing from the first.
var fontNames = map[style][]string{
	{}:           {"NotoSans-Regular", "MPLUS1p-Regular"},
	{bold: true}: {"NotoSans-Bold", "MPLUS1p-Bold"},
}

// fontSet maps PostScript names to font metrics.
type fontSet map[string]font.TTFLight

// pick returns the first font of the character's style that has the character.
func (f fontSet) pick(c char) (name string, ok bool) {
	names := fontNames[c.style]
	for _, name := range names {
		if _, ok := f[name].Chars[uint32(c.r)]; ok {
			return name, true
		}
	}
	return names[0], false
}

// width returns the width of a character relative to the font size.
func (f fontSet) width(c char) float64 {
	name, _ := f.pick(c)
	ttf := f[name]
	return float64(ttf.GlyphWidths[ttf.Chars[uint32(c.r)]]) / 1000
}

// engine is a pdfcpu configuration with its own font directory. Unlike the
// default configuration, it does not touch pdfcpu's global state, which the
// converter package relies on.
type engine struct {
	dir   string
	conf  *model.Configuration
	fonts fontSet
}

// current is installed on first use. pdfcpu reads the font files each time it
// creates a PDF, so they stay on disk until Close.
var (
	mu      sync.Mutex
	current *engine
)

// loadEngine requires mu to be held. A failure is not cached.
func loadEngine(ctx context.Context) (*engine, error) {
	if current != nil {
		return current, nil
	}
	dir, err := os.MkdirTemp("", "price-tag-tool-")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFonts, err)
	}
	e, err := newEngine(ctx, dir)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("%w: %w", ErrFonts, err), os.RemoveAll(dir))
	}
	current = e
	return e, nil
}

func newEngine(ctx context.Context, dir string) (*engine, error) {
	conf, err := model.LoadConfiguration(dir)
	if err != nil {
		return nil, err
	}
	fontDir, ok := conf.UserFontStore()
	if !ok {
		return nil, errors.New("configuration has no font directory")
	}

	repo := font.RepositoryForDir(fontDir)
	fonts := fontSet{}
	for _, names := range fontNames {
		for _, name := range names {
			data, err := fontFiles.ReadFile("fonts/" + name + ".ttf")
			if err != nil {
				return nil, err
			}
			if err := font.InstallFontFromBytesQuiet(fontDir, name, data); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	// The repository loads the directory once, so read it after all fonts are in.
	for _, names := range fontNames {
		for _, name := range names {
			ttf, ok, err := repo.UserFont(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if !ok {
				return nil, fmt.Errorf("%s is not installed", name)
			}
			fonts[name] = ttf
		}
	}
	return &engine{dir: dir, conf: conf, fonts: fonts}, nil
}

// closeEngine requires mu to be held.
func closeEngine() error {
	if current == nil {
		return nil
	}
	dir := current.dir
	current = nil
	return os.RemoveAll(dir)
}

// Close removes the installed fonts. A later Render installs them again.
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	return closeEngine()
}
