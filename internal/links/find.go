package links

import (
	"strings"

	"golang.org/x/net/html"
)

type Link struct{ URL, Text string }

type Image struct {
	URL string
	Alt bool
}

func Find(source string) ([]Link, []Image) {
	f := finder{open: -1}
	z := html.NewTokenizer(strings.NewReader(source))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return f.links, f.images
		case html.TextToken:
			f.addText(string(z.Text()))
		case html.EndTagToken:
			if z.Token().Data == "a" {
				f.open = -1
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			f.addTag(z.Token())
		}
	}
}

type finder struct {
	links  []Link
	images []Image
	open   int
}

func (f *finder) addText(text string) {
	if f.open < 0 {
		return
	}

	link := &f.links[f.open]
	link.Text = strings.Join(strings.Fields(link.Text+" "+text), " ")
}

func (f *finder) addTag(t html.Token) {
	switch t.Data {
	case "a", "area":
		f.open = -1
		href, ok := attribute(t, "href")
		if !ok {
			return
		}

		f.links = append(f.links, Link{URL: strings.TrimSpace(href)})
		if t.Data == "a" {
			f.open = len(f.links) - 1
		}
	case "img":
		src, _ := attribute(t, "src")
		alt, hasAlt := attribute(t, "alt")
		f.images = append(f.images, Image{URL: strings.TrimSpace(src), Alt: hasAlt})
		if f.open >= 0 && f.links[f.open].Text == "" {
			f.links[f.open].Text = strings.TrimSpace(alt)
		}
	}
}

func attribute(t html.Token, name string) (string, bool) {
	for _, a := range t.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}

	return "", false
}
