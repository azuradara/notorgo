package links

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

var attributePattern = regexp.MustCompile(`([^\s/>=]+)(?:\s*=\s*("[^"]*"|'[^']*'|[^\s>]+))?`)

type Param struct{ Name, Value string }

func Tag(source string, params []Param, skip string) string {
	if len(params) == 0 {
		return source
	}

	var out strings.Builder
	z := html.NewTokenizer(strings.NewReader(source))
	for {
		kind := z.Next()
		raw := string(z.Raw())
		if kind == html.ErrorToken {
			out.WriteString(raw)
			return out.String()
		}

		if kind == html.StartTagToken {
			raw = tagElement(raw, z.Token(), params, skip)
		}

		out.WriteString(raw)
	}
}

func tagElement(raw string, t html.Token, params []Param, skip string) string {
	if t.Data != "a" && t.Data != "area" {
		return raw
	}

	if _, untagged := attribute(t, "data-no-utm"); untagged {
		return raw
	}

	href, found := attribute(t, "href")
	if !found || strings.HasPrefix(href, skip) {
		return raw
	}

	tagged := addParams(href, params)
	if tagged == href {
		return raw
	}

	for _, match := range attributePattern.FindAllStringSubmatchIndex(raw, -1) {
		valueStart, valueEnd := match[4], match[5]
		if valueStart >= 0 && strings.EqualFold(raw[match[2]:match[3]], "href") {
			return raw[:valueStart] + `"` + html.EscapeString(tagged) + `"` + raw[valueEnd:]
		}
	}

	return raw
}

func addParams(link string, params []Param) string {
	link = strings.TrimSpace(link)
	u, err := url.Parse(link)
	if err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return link
	}

	query := u.Query()
	base, fragment, hasFragment := strings.Cut(link, "#")
	for _, p := range params {
		if query.Has(p.Name) {
			continue
		}

		if !strings.Contains(base, "?") {
			base += "?"
		} else if !strings.HasSuffix(base, "?") && !strings.HasSuffix(base, "&") {
			base += "&"
		}

		base += p.Name + "=" + url.QueryEscape(p.Value)
	}

	if hasFragment {
		return base + "#" + fragment
	}

	return base
}

func Untag(link string) string {
	base, rest, hasQuery := strings.Cut(link, "?")
	if !hasQuery {
		return link
	}

	query, fragment, hasFragment := strings.Cut(rest, "#")
	params := slices.DeleteFunc(strings.Split(query, "&"), func(param string) bool {
		return param == "" || strings.HasPrefix(param, "utm_")
	})
	if len(params) > 0 {
		base += "?" + strings.Join(params, "&")
	}

	if hasFragment {
		base += "#" + fragment
	}

	return base
}
