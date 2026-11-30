// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListCommentsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListCommentsRequest
		if err := httpx.ParsePath(r, &req); err != nil {
			writeError(w, r, http.StatusBadRequest, "invalid_slug", "An article slug is required.")
			return
		}

		var viewerID int64
		if token := sessionToken(r); token != "" && svcCtx.Accounts != nil {
			user, err := svcCtx.Accounts.User(r.Context(), token)
			if err == nil {
				viewerID = user.ID
			}
		}
		l := logic.NewListCommentsLogic(r.Context(), svcCtx)
		resp, err := l.ListComments(&req, viewerID)
		if err != nil {
			writeRPCError(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
