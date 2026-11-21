package main

import (
	_ "embed"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"mdflick/internal/document"
)

//go:embed resources/globe.svg
var readerGlobeSVG []byte

var readerGlobeIcon = ui.MustParseSVG(readerGlobeSVG)

func readerLinkIcon(dest string, size float32, color ui.Color) (markdown.InlineObject, bool) {
	path := localReaderPath(dest)
	var icon *ui.SVG
	switch {
	case path == "":
		scheme, _, _ := strings.Cut(dest, ":")
		if (!strings.EqualFold(scheme, "http") && !strings.EqualFold(scheme, "https")) ||
			document.NativePolicy().Link(dest) != document.OpenExternal {
			return markdown.InlineObject{}, false
		}
		icon = readerGlobeIcon
	case document.IsMarkdownPath(path):
		icon = readerMarkdownIcon
	}
	return markdown.InlineObject{
		Width: size * 1.04, Height: size * .72, Depth: size * .08,
		Draw: func(p *ui.Painter, r ui.Rect) {
			if icon != nil {
				p.Icon(icon, ui.Rect{X: r.X, Y: r.Y, W: r.H, H: r.H}, color)
				return
			}
			// Folded corner and two text lines, scaled with the link label.
			x, y := r.X+size*.08, r.Y+size*.06
			w, h, fold := size*.55, size*.68, size*.18
			stroke := max(1, size*.065)
			p.StrokePolyline([][2]float32{
				{x, y}, {x + w - fold, y}, {x + w, y + fold},
				{x + w, y + h}, {x, y + h}, {x, y},
			}, stroke, color)
			p.StrokePolyline([][2]float32{
				{x + w - fold, y}, {x + w - fold, y + fold}, {x + w, y + fold},
			}, stroke, color)
			for _, line := range []float32{.52, .74} {
				lineY := y + h*line
				p.StrokePolyline([][2]float32{{x + w*.24, lineY}, {x + w*.76, lineY}}, stroke, color)
			}
		},
	}, true
}

func localReaderPath(dest string) string {
	path := document.LocalFilePath(dest)
	if document.IsMarkdownPath(path) || isTextPreviewPath(path) {
		return path
	}
	return ""
}

func nativeReaderLink(dest string) document.LinkAction {
	if localReaderPath(dest) != "" {
		return document.OpenLocalDocument
	}
	return document.NativePolicy().Link(dest)
}
