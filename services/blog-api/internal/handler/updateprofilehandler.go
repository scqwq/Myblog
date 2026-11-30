package handler

import (
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func UpdateProfileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := requireUser(w, r, svcCtx)
		if user == nil {
			return
		}
		var req types.UpdateProfileRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		profile, err := logic.NewUpdateProfileLogic(r.Context(), svcCtx).UpdateProfile(user.ID, &req)
		if err != nil {
			writeAccountError(w, r, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, profile)
	}
}
