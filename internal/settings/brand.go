package settings

import (
	_ "embed"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/lucasb-eyer/go-colorful"
)

const defaultColor = "#171717"

var (
	//go:embed icon.svg
	iconSource string

	icon = template.Must(template.New("icon").Parse(iconSource))
)

type Brand struct {
	LogoURL     string `json:"logo_url" maxLength:"2048" doc:"The address of a square logo"`
	DarkLogoURL string `json:"dark_logo_url" maxLength:"2048" doc:"The logo in dark mode. Defaults to logo_url"`
	Color       string `json:"color" pattern:"^(#[0-9a-fA-F]{6})?$" patternDescription:"color such as #1a73e8" doc:"The color of the main button and the checkboxes, e.g. #1a73e8"`
}

func (b Brand) Ink() string {
	background, err := colorful.Hex(b.Color)
	if err != nil {
		return ""
	}

	red, green, blue := background.LinearRgb()
	if 0.2126*red+0.7152*green+0.0722*blue > 0.179 {
		return "#000000"
	}

	return "#ffffff"
}

func (s *Service) Icon(w http.ResponseWriter, r *http.Request) {
	current, err := s.Get(r.Context())
	if err != nil {
		slog.Error("icon failed", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	brand := current.Brand
	if brand.Color == "" {
		brand.Color = defaultColor
	}

	tile, _ := colorful.Hex(brand.Color)
	ink, _ := colorful.Hex(brand.Ink())
	h := w.Header()
	h.Set("Content-Type", "image/svg+xml")
	h.Set("Content-Security-Policy", "default-src 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-cache")
	if err := icon.Execute(w, map[string]string{
		"Tile": tile.Hex(),
		"Back": tile.BlendRgb(ink, 0.5).Hex(),
		"Ink":  ink.Hex(),
	}); err != nil {
		slog.Error("icon failed", "err", err)
	}
}
