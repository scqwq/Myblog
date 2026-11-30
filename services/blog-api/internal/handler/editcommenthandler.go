package handler

import (
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func EditCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := requireUser(w, r, svcCtx)
		if user == nil {
			return
		}
		var req types.EditCommentRequest
		var payload struct {
			Body string `json:"body"`
		}
		if !readCommentPath(w, r, &req) || !decodeJSON(w, r, &payload) {
			return
		}
		req.Body = payload.Body
		result, err := logic.NewEditCommentLogic(r.Context(), svcCtx).EditComment(&req, user.ID)
		if err != nil {
			writeRPCError(w, r, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
