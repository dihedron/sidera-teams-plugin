package teams

import (
	"strings"

	"github.com/dihedron/sidera/pkg/sdk"
)

// maxLine and maxLines bound the text of a card, in characters and in lines:
// Teams refuses a message of more than 28 KB. The notices of sidera are far
// shorter.
const (
	maxLine  = 300
	maxLines = 10
)

// message is what a webhook of Workflows takes: a message with a card.
type message struct {
	Type        string       `json:"type"`
	Attachments []attachment `json:"attachments"`
}

type attachment struct {
	ContentType string  `json:"contentType"`
	ContentURL  *string `json:"contentUrl"` // Workflows wants it, and null
	Content     card    `json:"content"`
}

// card is an Adaptive Card, https://adaptivecards.microsoft.com.
type card struct {
	Schema  string   `json:"$schema"`
	Type    string   `json:"type"`
	Version string   `json:"version"`
	Body    []block  `json:"body"`
	Actions []action `json:"actions,omitempty"`
}

// block is a RichTextBlock with one line of text. A TextBlock reads its text as
// Markdown, in which a name could be a link or an image; the text of a TextRun
// is shown as it is.
type block struct {
	Type    string `json:"type"`
	Spacing string `json:"spacing,omitempty"`
	Inlines []run  `json:"inlines"`
}

type run struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Weight   string `json:"weight,omitempty"`
	Size     string `json:"size,omitempty"`
	Color    string `json:"color,omitempty"`
	FontType string `json:"fontType,omitempty"`
}

type action struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// colors are those of the titles; the other events have the one of the text.
var colors = map[string]string{
	"failed": "attention", "stopped": "attention", "waiting": "warning", "left out": "warning", "recovered": "good", "succeeded": "good",
}

// cardOf makes the card of a notice: its subject, its text and a button that
// opens the page.
func cardOf(n sdk.Notice) message {
	line := func(spacing string, r run) block {
		r.Type, r.Text = "TextRun", cut(r.Text)
		return block{Type: "RichTextBlock", Spacing: spacing, Inlines: []run{r}}
	}
	body := []block{line("", run{Text: n.Subject, Weight: "bolder", Size: "medium", Color: colors[n.Event]})}

	// a sentence, an empty line, and facts in columns; the address is in the button
	spacing, font := "default", ""
	for text := range strings.Lines(strings.TrimSuffix(strings.TrimSpace(n.Text), n.URL)) {
		text = strings.TrimSpace(text)
		switch {
		case text == "":
			spacing, font = "default", "monospace"
		case len(body) <= maxLines:
			body = append(body, line(spacing, run{Text: text, FontType: font}))
			spacing = "none"
		}
	}
	c := card{Schema: "http://adaptivecards.io/schemas/adaptive-card.json", Type: "AdaptiveCard", Version: "1.4", Body: body}
	if n.URL != "" {
		c.Actions = []action{{Type: "Action.OpenUrl", Title: "Open in sidera", URL: n.URL}}
	}
	return message{Type: "message", Attachments: []attachment{{ContentType: "application/vnd.microsoft.card.adaptive", Content: c}}}
}

// cut shortens a line that is too long for a card.
func cut(text string) string {
	if r := []rune(text); len(r) > maxLine {
		return string(r[:maxLine-3]) + "..."
	}
	return text
}
