package handler

import (
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
)

func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := logic.NewLogoutLogic(r.Context(), svcCtx).Logout(sessionToken(r)); err != nil {
			writeAccountError(w, r, err)
			return
		}
		setSessionCookie(w, "", -1, svcCtx.SecureCookie)
		w.WriteHeader(http.StatusNoContent)
	}
}
