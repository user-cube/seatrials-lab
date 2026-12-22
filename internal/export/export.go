// Package export writes the tasks as JSON for the Sea Trials website.
package export

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/user-cube/seatrials-lab/internal/task"
)

type file struct {
	Domains []domain `json:"domains"`
	Tasks   []entry  `json:"tasks"`
}

type domain struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

type entry struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Domain  string   `json:"domain"`
	Topics  []string `json:"topics"`
	Minutes int      `json:"minutes"`
	Points  int      `json:"points"`
	Checks  []check  `json:"checks"`
	// Statement and Solution are HTML.
	Statement string `json:"statement"`
	Solution  string `json:"solution"`
}

type check struct {
	Name   string `json:"name"`
	Points int    `json:"points"`
}

// Write exports the tasks of one exam, in the order of the list command.
func Write(w io.Writer, all []*task.Task) error {
	var out file
	for _, t := range all {
		if n := len(out.Domains); n == 0 || out.Domains[n-1].Name != t.Domain {
			out.Domains = append(out.Domains, domain{t.Domain, t.Exam.Domains[t.Domain]})
		}
		e := entry{ID: t.ID, Title: t.Title, Domain: t.Domain, Topics: t.Topics, Minutes: t.Minutes, Points: t.Points()}
		for _, c := range t.Checks {
			e.Checks = append(e.Checks, check{c.Name, c.Points})
		}
		var err error
		if e.Statement, err = html(t.Statement); err != nil {
			return err
		}
		if e.Solution, err = html(t.Explanation); err != nil {
			return err
		}
		out.Tasks = append(out.Tasks, e)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// markdown drops raw HTML, which is the default of goldmark.
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(forPage{}, 100))),
)

func html(source string) (string, error) {
	var b bytes.Buffer
	err := markdown.Convert([]byte(source), &b)
	return strings.TrimSpace(b.String()), err
}

// forPage fits a text into the page of its task: the page has the title, so
// the first heading goes away and the others go one level down.
type forPage struct{}

func (forPage) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	var title ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			if n.Level == 1 {
				title = n
			}
			n.Level++
		case *ast.Link:
			n.SetAttributeString("target", []byte("_blank"))
			n.SetAttributeString("rel", []byte("noopener"))
		}
		return ast.WalkContinue, nil
	})
	if title != nil {
		doc.RemoveChild(doc, title)
	}
}
