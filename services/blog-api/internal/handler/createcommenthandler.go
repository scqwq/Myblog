package handler

import (
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := requireUser(w, r, svcCtx)
		if user == nil {
			return
		}
		var req types.CreateCommentRequest
		var payload struct {
			Body string `json:"body"`
		}
		if !readCommentPath(w, r, &req) || !decodeJSON(w, r, &payload) {
			return
		}
		req.Body = payload.Body
		result, err := logic.NewCreateCommentLogic(r.Context(), svcCtx).CreateComment(&req, user)
		if err != nil {
			writeRPCError(w, r, err)
			return
		}
		httpx.WriteJsonCtx(r.Context(), w, http.StatusCreated, result)
	}
}
