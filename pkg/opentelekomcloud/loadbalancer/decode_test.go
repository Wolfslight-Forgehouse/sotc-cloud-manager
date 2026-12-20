package loadbalancer

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// An unreadable list response must not be mistaken for an empty list.
func TestClient_UndecodableListIsError(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(*ELBv3Client) error{
		"EnsureMembers":   func(c *ELBv3Client) error { return c.EnsureMembers(ctx, "pool", newTestNodes(1), 30080) },
		"ListListeners":   func(c *ELBv3Client) error { _, err := c.ListListeners(ctx, "lb"); return err },
		"DeleteListeners": func(c *ELBv3Client) error { return c.DeleteListeners(ctx, "lb") },
		"DeletePools":     func(c *ELBv3Client) error { return c.DeletePools(ctx, "lb") },
		"FindEIPByPortID": func(c *ELBv3Client) error { _, err := c.FindEIPByPortID(ctx, "port"); return err },
		"ListSecurityGroupRules": func(c *ELBv3Client) error {
			_, err := c.ListSecurityGroupRules(ctx, "sg")
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			client := newTestClient(t, NewMockELBServer(t))
			client.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet && !strings.HasSuffix(r.URL.Path, "/auth/tokens") {
					t.Errorf("unexpected %s %s after unreadable list", r.Method, r.URL.Path)
				}
				status := http.StatusOK
				if r.Method == http.MethodPost {
					status = http.StatusCreated
				}
				return &http.Response{StatusCode: status, Header: http.Header{"X-Subject-Token": {"token"}}, Body: io.NopCloser(strings.NewReader("<html>bad gateway</html>"))}, nil
			})
			if err := call(client); err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}

// A missing rule blocks traffic, a duplicate one is only rejected by the API.
func TestClient_EnsureSecurityGroupRuleCreatesDespiteUnreadableList(t *testing.T) {
	client := newTestClient(t, NewMockELBServer(t))
	created := false
	client.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/security-group-rules") {
			created = true
		}
		status := http.StatusOK
		if r.Method == http.MethodPost {
			status = http.StatusCreated
		}
		return &http.Response{StatusCode: status, Header: http.Header{"X-Subject-Token": {"token"}}, Body: io.NopCloser(strings.NewReader("<html>bad gateway</html>"))}, nil
	})
	if err := client.EnsureSecurityGroupRule(context.Background(), "sg", "tcp", 80, "0.0.0.0/0"); err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Error("rule was not created")
	}
}
