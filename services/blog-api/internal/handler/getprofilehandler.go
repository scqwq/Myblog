package handler

import (
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/account"
	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetProfileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := sessionToken(r)
		if token == "" {
			writeAccountError(w, r, account.ErrSession)
			return
		}
		profile, err := logic.NewGetProfileLogic(r.Context(), svcCtx).GetProfile(token)
		if err != nil {
			writeAccountError(w, r, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, profile)
	}
}
