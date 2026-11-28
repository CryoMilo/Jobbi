// Package pdf renders a resume to an ATS-safe PDF and reads PDFs back the way an ATS does.
package pdf

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"net"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"jobbi/api/internal/profile"
)

type Renderer interface {
	Render(ctx context.Context, r profile.Profile) ([]byte, error)
}

type TextFunc func([]byte) (string, error)
type PagesFunc func([]byte) (int, error)

//go:embed template.html
var templateHTML string

var hyphenated = regexp.MustCompile(`\S*\w-\w\S*`)

// nw escapes s and wraps hyphenated words so they never wrap mid-word
// (a wrapped hyphen merges the halves in PDF text extraction).
func nw(s string) template.HTML {
	esc := template.HTMLEscapeString(s)
	return template.HTML(hyphenated.ReplaceAllStringFunc(esc, func(w string) string {
		return `<span class="nw">` + w + `</span>`
	}))
}

func nwAll(items ...string) []template.HTML {
	var out []template.HTML
	for _, s := range items {
		if strings.TrimSpace(s) != "" {
			out = append(out, nw(s))
		}
	}
	return out
}

func nwList(items []string) []template.HTML { return nwAll(items...) }

func join(items []template.HTML, sep string) template.HTML {
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = string(it)
	}
	return template.HTML(strings.Join(parts, template.HTMLEscapeString(sep)))
}

var tmpl = template.Must(template.New("resume").Funcs(template.FuncMap{"nw": nw, "nwAll": nwAll, "nwList": nwList,
	"join": join}).Parse(templateHTML))

// HTML renders the resume template.
func HTML(r profile.Profile) (string, error) {
	var b bytes.Buffer
	if err := tmpl.Execute(&b, r); err != nil {
		return "", err
	}
	return b.String(), nil
}

// FileName is the download name: "<Full Name> - Resume.pdf".
func FileName(r profile.Profile) string {
	return strings.TrimSpace(r.Contact.FullName) + " - Resume.pdf"
}

type chromeRenderer struct{ url string }

// NewChromeRenderer prints PDFs on a remote headless Chrome, e.g. "http://chrome:9222".
func NewChromeRenderer(devtoolsURL string) Renderer { return &chromeRenderer{url: devtoolsURL} }

// wsURL resolves the host to an IP: headless Chrome rejects DevTools
// requests whose Host header is a name other than localhost.
func (c *chromeRenderer) wsURL() (string, error) {
	u, err := url.Parse(c.url)
	if err != nil {
		return "", err
	}
	host, port := u.Hostname(), u.Port()
	if net.ParseIP(host) == nil && host != "localhost" {
		ips, err := net.LookupHost(host)
		if err != nil || len(ips) == 0 {
			return "", fmt.Errorf("resolve chrome host: %w", err)
		}
		host = ips[0]
	}
	return "ws://" + net.JoinHostPort(host, port), nil
}

func (c *chromeRenderer) Render(ctx context.Context, r profile.Profile) ([]byte, error) {
	html, err := HTML(r)
	if err != nil {
		return nil, err
	}
	ws, err := c.wsURL()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	actx, cancelA := chromedp.NewRemoteAllocator(ctx, ws)
	defer cancelA()
	tctx, cancelT := chromedp.NewContext(actx)
	defer cancelT()
	var out []byte
	err = chromedp.Run(tctx,
		chromedp.Navigate("about:blank"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			tree, err := page.GetFrameTree().Do(ctx)
			if err != nil {
				return err
			}
			return page.SetDocumentContent(tree.Frame.ID, html).Do(ctx)
		}),
		chromedp.ActionFunc(func(ctx context.Context) error {
			b, _, err := page.PrintToPDF().WithPreferCSSPageSize(true).WithPrintBackground(false).
				WithDisplayHeaderFooter(false).Do(ctx)
			out = b
			return err
		}),
	)
	return out, err
}
