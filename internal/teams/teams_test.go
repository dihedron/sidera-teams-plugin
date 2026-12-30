package teams

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dihedron/sidera/pkg/sdk"
	"github.com/dihedron/sidera/pkg/sdk/sdktest"
)

// workflow is a webhook of Workflows that answers with a status and keeps the
// last message. The client of the plugin trusts it for the test.
type workflow struct {
	mu     sync.Mutex
	status int
	last   []byte
	url    string
}

func newWorkflow(t *testing.T) *workflow {
	w := &workflow{status: http.StatusAccepted}
	s := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		defer w.mu.Unlock()
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" || r.URL.Query().Get("sig") != "of-the-test" {
			t.Errorf("%s %s, %v", r.Method, r.URL, r.Header)
		}
		w.last, _ = io.ReadAll(r.Body)
		if w.status == 0 {
			select { // a workflow that hangs
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
			return
		}
		rw.Header().Set("Location", "/elsewhere")
		rw.WriteHeader(w.status)
		_, _ = rw.Write([]byte("about " + r.URL.String()))
	}))
	t.Cleanup(s.Close)
	was := client.Transport
	client.Transport = s.Client().Transport
	t.Cleanup(func() { client.Transport = was })
	w.url = s.URL + "/workflows/1/triggers/manual/paths/invoke?sig=of-the-test"
	t.Setenv("TEAMS_URL", w.url)
	return w
}

func (w *workflow) answers(status int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.status = status
}

func (w *workflow) message() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.last
}

const fromEnv = "url: env:TEAMS_URL\n"

func TestChannel(t *testing.T) {
	w := newWorkflow(t)
	sdktest.Channel(t, Plugin(), "teams", fromEnv, func(n sdk.Notice) {
		var m message
		if err := json.Unmarshal(w.message(), &m); err != nil {
			t.Fatal(err)
		}
		if m.Type != "message" || len(m.Attachments) != 1 || m.Attachments[0].ContentType != "application/vnd.microsoft.card.adaptive" {
			t.Fatalf("not a message with a card: %+v", m)
		}
		if !strings.Contains(string(w.message()), `"contentUrl":null`) {
			t.Error("no contentUrl")
		}
		c := m.Attachments[0].Content
		if len(c.Actions) != 1 || c.Actions[0].Type != "Action.OpenUrl" || c.Actions[0].URL != n.URL {
			t.Errorf("the button: %+v, want %s", c.Actions, n.URL)
		}
		// every text of the card is one that Teams does not read as Markdown
		var lines []string
		for _, b := range c.Body {
			if b.Type != "RichTextBlock" || len(b.Inlines) != 1 || b.Inlines[0].Type != "TextRun" {
				t.Fatalf("%+v", b)
			}
			lines = append(lines, b.Inlines[0].Text)
		}
		if lines[0] != n.Subject || n.Voyage.Name != "" && !strings.Contains(strings.Join(lines[1:], "\n"), n.Voyage.Name) {
			t.Errorf("%q, want what is in %q", lines, n.Text)
		}
	})
}

func TestAnswers(t *testing.T) {
	w := newWorkflow(t)
	for status, kind := range map[int]string{
		401: "permission", 403: "permission", 404: "not_found", 410: "not_found", 408: "unavailable", 429: "unavailable", 502: "unavailable",
		400: "invalid_argument", 302: "invalid_argument", 0: "timeout",
	} {
		w.answers(status)
		sdktest.ChannelFails(t, Plugin(), "teams", fromEnv, kind)
	}
}

func TestAddress(t *testing.T) {
	for _, u := range []string{
		"http://example.org/workflows/1", "https:///workflows/1", "prod-1.westeurope.logic.azure.com/workflows/1", "https://user:pw@example.org/", "https://example.org/%zz",
		"https://contoso.webhook.office.com/webhookb2/1", "https://CONTOSO.WEBHOOK.OFFICE.COM/webhookb2/1",
	} {
		t.Setenv("TEAMS_URL", u)
		sdktest.ChannelFails(t, Plugin(), "teams", fromEnv, "invalid_argument")
	}
	// nobody listens there
	t.Setenv("TEAMS_URL", "https://127.0.0.1:1/workflows/1?sig=of-the-test")
	sdktest.ChannelFails(t, Plugin(), "teams", fromEnv, "unavailable")
	err := send(t.Context(), settings{URL: sdk.Secret("https://127.0.0.1:1/workflows/1?sig=of-the-test")}, sdk.Notice{})
	if err == nil || strings.Contains(err.Error(), "sig=") || strings.Contains(err.Error(), "/workflows") {
		t.Errorf("the error has a part of the address: %v", err)
	}
}

// The card of a failed run, as sidera words it.
func TestCard(t *testing.T) {
	c := cardOf(sdk.Notice{
		Event: "failed", Subject: "[sidera] nightly failed", URL: "https://sidera.example.org/runs/7",
		Text: "The voyage nightly failed.\n\nRun        7, apply\nAsked by   alice\n\nhttps://sidera.example.org/runs/7\n",
	}).Attachments[0].Content
	want := []run{
		{Type: "TextRun", Text: "[sidera] nightly failed", Weight: "bolder", Size: "medium", Color: "attention"},
		{Type: "TextRun", Text: "The voyage nightly failed."},
		{Type: "TextRun", Text: "Run        7, apply", FontType: "monospace"},
		{Type: "TextRun", Text: "Asked by   alice", FontType: "monospace"},
	}
	if len(c.Body) != len(want) {
		t.Fatalf("%d blocks: %+v", len(c.Body), c.Body)
	}
	for i, w := range want {
		if c.Body[i].Inlines[0] != w {
			t.Errorf("%d: %+v, want %+v", i, c.Body[i].Inlines[0], w)
		}
	}
	if c.Body[2].Spacing != "default" || c.Body[3].Spacing != "none" {
		t.Errorf("spacing: %+v", c.Body)
	}
}

// FuzzCard: whatever the names are, the message is JSON of a size that Teams
// takes.
func FuzzCard(f *testing.F) {
	for _, n := range sdktest.Notices() {
		f.Add(n.Event, n.Subject, n.Text, n.URL)
	}
	f.Add("failed", strings.Repeat("é", 5000), strings.Repeat("<日本>\n\n", 5000), "")
	f.Fuzz(func(t *testing.T, event, subject, text, url string) {
		if len(url) > 1000 {
			t.Skip("sidera makes the address")
		}
		c := cardOf(sdk.Notice{Event: event, Subject: subject, Text: text, URL: url})
		b, err := json.Marshal(c)
		if err != nil || !json.Valid(b) || len(b) > 28<<10 {
			t.Fatalf("%v: %d bytes: %s", err, len(b), b)
		}
		if body := c.Attachments[0].Content.Body; len(body) < 1 || len(body) > maxLines+1 {
			t.Errorf("%d lines", len(body))
		}
	})
}
