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

func UpdateAppearanceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := requireUser(w, r, svcCtx)
		if user == nil {
			return
		}
		var req types.UpdateAppearanceRequest
		if !decodeJSON(w, r, &req) {
			return
		}

		l := logic.NewUpdateAppearanceLogic(r.Context(), svcCtx)
		resp, err := l.UpdateAppearance(user.ID, &req)
		if err != nil {
			writeAccountError(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
