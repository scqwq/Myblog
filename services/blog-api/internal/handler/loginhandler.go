package handler

import (
	"net/http"
	"time"

	"github.com/scqwq/myblog/services/blog-api/internal/account"
	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		profile, token, err := logic.NewLoginLogic(r.Context(), svcCtx).Login(&req)
		if err != nil {
			writeAccountError(w, r, err)
			return
		}
		setSessionCookie(w, token, int(account.SessionDuration/time.Second), svcCtx.SecureCookie)
		httpx.OkJsonCtx(r.Context(), w, profile)
	}
}
