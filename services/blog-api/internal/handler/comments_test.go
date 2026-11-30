package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"github.com/scqwq/myblog/services/interaction-rpc/interaction"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"google.golang.org/grpc"
)

type commentReader struct {
	interaction.Interaction
}

func (commentReader) ListComments(_ context.Context, in *commentpb.ListCommentsRequest, _ ...grpc.CallOption) (*commentpb.ListCommentsResponse, error) {
	return &commentpb.ListCommentsResponse{Comments: []*commentpb.Comment{
		{Id: 1, Slug: in.GetSlug(), Author: "Reader", Body: "Public comment", UserId: 42},
	}}, nil
}

func TestPublicReadAndAuthenticatedWrite(t *testing.T) {
	svcCtx := &svc.ServiceContext{Comments: commentReader{}}
	url := "http://127.0.0.1:25959/api/posts/start-here/comments"
	for _, test := range []struct {
		method, site string
		handler      http.HandlerFunc
		want         int
	}{
		{http.MethodGet, "same-origin", ListCommentsHandler(svcCtx), http.StatusOK},
		{http.MethodPost, "same-origin", CreateCommentHandler(svcCtx), http.StatusUnauthorized},
		{http.MethodPatch, "same-origin", EditCommentHandler(svcCtx), http.StatusUnauthorized},
		{http.MethodPost, "cross-site", CreateCommentHandler(svcCtx), http.StatusForbidden},
	} {
		t.Run(test.method+"/"+test.site, func(t *testing.T) {
			request := httptest.NewRequest(test.method, url, strings.NewReader(`{"body":"Hello"}`))
			request.Header.Set("Sec-Fetch-Site", test.site)
			request.Header.Set("Content-Type", "application/json")
			request = pathvar.WithVars(request, map[string]string{"slug": "start-here", "id": "1"})
			response := httptest.NewRecorder()
			APIProtection(test.handler)(response, request)
			if response.Code != test.want {
				t.Fatalf("got %d want %d response=%s", response.Code, test.want, response.Body)
			}
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("API response must not be cached")
			}
			if test.method == http.MethodGet {
				json := response.Body.String()
				if !strings.Contains(json, "Public comment") || strings.Contains(json, "userId") || strings.Contains(json, "canEdit") {
					t.Fatalf("unexpected public response: %s", json)
				}
			}
		})
	}
}
