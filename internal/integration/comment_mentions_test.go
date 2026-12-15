package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.bitnp.net/BITNP/guild-go/internal/access"
	"git.bitnp.net/BITNP/guild-go/internal/auth"
	"git.bitnp.net/BITNP/guild-go/internal/comments"
	"git.bitnp.net/BITNP/guild-go/internal/events"
	"git.bitnp.net/BITNP/guild-go/internal/httpapi"
	"git.bitnp.net/BITNP/guild-go/internal/nodes"
	"git.bitnp.net/BITNP/guild-go/internal/users"
)

func TestCommentMentions(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	root, err := f.nodes.Create(ctx, f.admin, nodes.CreateRequest{Title: "提及测试"})
	if err != nil {
		t.Fatal(err)
	}
	var revoked atomic.Bool
	keycloak := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/realms/bitnp/protocol/openid-connect/token":
			_, _ = fmt.Fprint(w, `{"access_token":"test-keycloak-token","expires_in":300}`)
		case "/admin/realms/bitnp/users/bob", "/admin/realms/bitnp/users/carol":
			_, _ = fmt.Fprint(w, `{"firstName":"同名成员","enabled":true}`)
		case "/admin/realms/bitnp/users/admin":
			_, _ = fmt.Fprint(w, `{"username":"admin","enabled":true}`)
		case "/admin/realms/bitnp/users/bob/role-mappings/realm/composite":
			if revoked.Load() {
				_, _ = fmt.Fprint(w, `[]`)
			} else {
				_, _ = fmt.Fprint(w, `[{"name":"permission-techdept-access"}]`)
			}
		case "/admin/realms/bitnp/users/carol/role-mappings/realm/composite",
			"/admin/realms/bitnp/users/admin/role-mappings/realm/composite":
			_, _ = fmt.Fprint(w, `[{"name":"permission-techdept-access"}]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(keycloak.Close)

	sessions := auth.NewStore(time.Minute)
	sessionID, csrf, err := sessions.Create("admin", "admin", "", "", f.admin.Permissions)
	if err != nil {
		t.Fatal(err)
	}
	publicURL, _ := url.Parse("http://guild.example")
	authService := auth.NewService(nil, sessions, nil, publicURL, false, nil)
	userService := users.NewService(users.NewRepository(f.pool), users.NewDirectory(users.NewKeycloakAdmin(
		keycloak.URL+"/admin/realms/bitnp", "guild", "secret", keycloak.URL+"/realms/bitnp",
	)))
	broker := events.NewBroker()
	feed := events.NewRepository(f.pool)
	commentService := comments.NewService(comments.NewRepository(f.pool).WithBroker(broker), userService, access.New(f.pool), f.store)
	handler := httpapi.New(f.pool, authService, userService, f.nodes, commentService).
		WithInternalAPI("test-internal", userService).WithInternalFeed("test-internal", feed, broker).Handler()

	path := fmt.Sprintf("/api/nodes/%d/comments", root.ID)
	publish := func(input comments.CreateRequest, status int) comments.Comment {
		t.Helper()
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
		request.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: sessionID})
		request.Header.Set("X-CSRF-Token", csrf)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != status {
			t.Fatalf("publish: got %d, want %d: %s", response.Code, status, response.Body)
		}
		var result comments.Comment
		if status == http.StatusCreated {
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	publish(comments.CreateRequest{Body: "@同名成员"}, http.StatusCreated)
	publish(comments.CreateRequest{
		Body: "@同名成员", Mentions: []comments.Mention{{Subject: "carol", Start: 0, End: 5}},
	}, http.StatusCreated)
	publish(comments.CreateRequest{
		Body: "@同名成员", Mentions: []comments.Mention{{Subject: "unknown", Start: 0, End: 5}}, NotifyQQ: true,
	}, http.StatusBadRequest)
	publish(comments.CreateRequest{
		Body: "@假名", Mentions: []comments.Mention{{Subject: "bob", Start: 0, End: 3}}, NotifyQQ: true,
	}, http.StatusBadRequest)
	input := comments.CreateRequest{
		Body: "  🙂 @同名成员 @同名成员 @同名成员 @admin  ",
		Mentions: []comments.Mention{
			{Subject: "bob", Start: 4, End: 9},
			{Subject: "bob", Start: 10, End: 15},
			{Subject: "carol", Start: 16, End: 21},
			{Subject: "admin", Start: 22, End: 28},
		},
		NotifyQQ: true,
	}
	input.AttachmentIDs = []int64{99}
	publish(input, http.StatusBadRequest)
	input.AttachmentIDs = nil
	comment := publish(input, http.StatusCreated)
	if comment.Body != strings.TrimSpace(input.Body) || len(comment.Mentions) != 4 || comment.Mentions[0].Start != 2 {
		t.Fatalf("published comment: %+v", comment)
	}
	progress, err := commentService.Progress(ctx, f.carol, root.ID, nil, 10)
	if err != nil || len(progress.Items) != 3 || len(progress.Items[0].Comment.Mentions) != 4 {
		t.Fatalf("progress: %+v, %v", progress, err)
	}
	batch, err := feed.ListAfter(ctx, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	var recipients []string
	for _, event := range batch.Items {
		if event.Kind != events.KindMentionRequested {
			continue
		}
		var payload struct {
			RecipientSubject string `json:"recipientSubject"`
			CommentID        int64  `json:"commentId"`
		}
		if err := json.Unmarshal(event.Payload, &payload); err != nil || payload.CommentID != comment.ID ||
			event.ActorSubject != "admin" || event.NodeID == nil || *event.NodeID != root.ID ||
			strings.Contains(string(event.Payload), "同名成员") {
			t.Fatalf("mention event: %+v (%s), %v", event, event.Payload, err)
		}
		recipients = append(recipients, payload.RecipientSubject)
	}
	if strings.Join(recipients, ",") != "bob,carol" {
		t.Fatalf("notification recipients: %v", recipients)
	}

	lookup := func(subject string, status int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet,
			fmt.Sprintf("/api/internal/nodes/%d/comments/%d/mention", root.ID, comment.ID), nil)
		request.Header.Set("Authorization", "Bearer test-internal")
		request.Header.Set("X-Act-As-Subject", subject)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != status {
			t.Fatalf("lookup: got %d, want %d: %s", response.Code, status, response.Body)
		}
		return response
	}
	live := lookup("bob", http.StatusOK)
	var source comments.MentionContext
	if err := json.Unmarshal(live.Body.Bytes(), &source); err != nil ||
		source.NodeTitle != root.Title || source.SenderName != "admin" ||
		strings.Contains(live.Body.String(), "同名成员") {
		t.Fatalf("live source: %s, %v", live.Body, err)
	}
	revoked.Store(true)
	lookup("bob", http.StatusForbidden)
	if err := commentService.Delete(ctx, f.admin, comment.ID); err != nil {
		t.Fatal(err)
	}
	lookup("carol", http.StatusNotFound)
}
