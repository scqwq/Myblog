package handler

import (
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
)

func SendCodeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SendCodeRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		err := logic.NewSendCodeLogic(r.Context(), svcCtx).SendCode(&req)
		if err != nil {
			writeAccountError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
