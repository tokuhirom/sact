// Command sact-screenshot renders the sact TUI with demo data and writes PNG
// screenshots, so the images in the README can be regenerated without
// credentials or a real terminal.
//
//	go run ./cmd/sact-screenshot -out docs/screenshots
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	ansitoimage "github.com/pavelpatrin/go-ansi-to-image"
	"github.com/tokuhirom/sact/internal"
)

func main() {
	outDir := flag.String("out", "docs/screenshots", "Directory to write PNG files to")
	cols := flag.Int("cols", 100, "Terminal width in columns")
	rows := flag.Int("rows", 24, "Terminal height in rows")
	ansiOut := flag.Bool("ansi", false, "Also write the raw ANSI text next to each PNG")
	flag.Parse()

	// The model logs through slog; keep that out of the tool's output.
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	// The output is not a terminal, so lipgloss would otherwise strip all
	// colors.
	lipgloss.SetColorProfile(termenv.ANSI256)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatalf("failed to create output directory: %v", err)
	}

	for _, scene := range internal.ScreenshotScenes(*cols, *rows) {
		config := ansitoimage.DefaultConfig
		config.PageCols = *cols
		// Some screens (the resource type selector, for one) are taller
		// than the window; grow the image rather than cut them off.
		config.PageRows = max(*rows, strings.Count(strings.TrimRight(scene.View, "\n"), "\n")+1)

		converter, err := ansitoimage.NewConverter(config)
		if err != nil {
			log.Fatalf("failed to create converter: %v", err)
		}
		if err := converter.Parse(expandBrightColors(scene.View)); err != nil {
			log.Fatalf("failed to parse %s: %v", scene.Name, err)
		}
		png, err := converter.ToPNG()
		if err != nil {
			log.Fatalf("failed to encode %s: %v", scene.Name, err)
		}

		path := filepath.Join(*outDir, scene.Name+".png")
		if err := os.WriteFile(path, png, 0o644); err != nil {
			log.Fatalf("failed to write %s: %v", path, err)
		}
		fmt.Println(path)

		if *ansiOut {
			txt := filepath.Join(*outDir, scene.Name+".ansi")
			if err := os.WriteFile(txt, []byte(scene.View), 0o644); err != nil {
				log.Fatalf("failed to write %s: %v", txt, err)
			}
		}
	}
}

var sgrPattern = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// expandBrightColors rewrites the bright 16-color SGR codes (90-97, 100-107)
// as their 256-color equivalents. lipgloss emits the short codes for colors
// 8-15 under every profile, but the converter's ANSI parser ignores them and
// would draw that text in the default white.
func expandBrightColors(s string) string {
	return sgrPattern.ReplaceAllStringFunc(s, func(seq string) string {
		params := strings.Split(sgrPattern.FindStringSubmatch(seq)[1], ";")
		for i := 0; i < len(params); i++ {
			// Leave the arguments of extended colors untouched.
			if params[i] == "38" || params[i] == "48" {
				if i+1 < len(params) && params[i+1] == "5" {
					i += 2
				} else if i+1 < len(params) && params[i+1] == "2" {
					i += 4
				}
				continue
			}
			n, err := strconv.Atoi(params[i])
			if err != nil {
				continue
			}
			switch {
			case n >= 90 && n <= 97:
				params[i] = fmt.Sprintf("38;5;%d", n-90+8)
			case n >= 100 && n <= 107:
				params[i] = fmt.Sprintf("48;5;%d", n-100+8)
			}
		}
		return "\x1b[" + strings.Join(params, ";") + "m"
	})
}
