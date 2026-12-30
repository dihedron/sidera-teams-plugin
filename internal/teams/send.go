package teams

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/dihedron/sidera/pkg/sdk"
)

// settings are what the configuration of the server has under settings.
type settings struct {
	URL sdk.Secret `sidera:"url,required" doc:"the address that the workflow of Teams shows, which is a secret: whoever has it can write to the channel"`
}

// client follows no redirect: the message is for this address only.
var client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// address checks the address of the webhook. The errors do not have it, as it
// is a secret.
func address(text string) error {
	u, err := url.Parse(text)
	switch {
	case err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil:
		return sdk.Errorf("invalid_argument", "url: want the address of a workflow of Teams, which starts with https://")
	case strings.HasSuffix(strings.ToLower(u.Hostname()), ".webhook.office.com"):
		return sdk.Errorf("invalid_argument", "url: this is the address of a connector of Office 365, which Microsoft retired in May 2026: make a workflow instead")
	}
	return nil
}

// send posts one notice, once.
func send(ctx context.Context, s settings, n sdk.Notice) error {
	if err := address(string(s.URL)); err != nil {
		return err
	}
	body, err := json.Marshal(cardOf(n))
	if err != nil {
		return err
	}
	q, err := http.NewRequestWithContext(ctx, http.MethodPost, string(s.URL), bytes.NewReader(body))
	if err != nil {
		return sdk.Errorf("invalid_argument", "url: want the address of a workflow of Teams")
	}
	q.Header.Set("Content-Type", "application/json")
	r, err := client.Do(q)
	if err != nil {
		// the error of the client has the address in front
		if e, ok := errors.AsType[*url.Error](err); ok {
			err = e.Err
		}
		return sdk.Errorf("unavailable", "Teams cannot be reached: %v", err)
	}
	_ = r.Body.Close() // what it says may repeat the address
	return answer(r.StatusCode)
}

// answer is the error for the status of an answer. Workflows says 202 when it
// takes a message, before it is in the channel.
func answer(code int) error {
	switch {
	case code >= 200 && code < 300:
		return nil
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return sdk.Errorf("permission", "Teams answers %d: the address is not complete or no longer valid, or the workflow does not let anyone in", code)
	case code == http.StatusNotFound || code == http.StatusGone:
		return sdk.Errorf("not_found", "Teams answers %d: there is no such workflow", code)
	case code == http.StatusRequestTimeout || code == http.StatusTooManyRequests || code >= 500:
		return sdk.Errorf("unavailable", "Teams answers %d", code)
	}
	return sdk.Errorf("invalid_argument", "Teams answers %d: the workflow is turned off, or does not take a card", code)
}
