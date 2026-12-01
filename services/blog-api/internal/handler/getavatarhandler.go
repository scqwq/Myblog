// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net/http"
	"time"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func GetAvatarHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, err := logic.NewGetAvatarLogic(svcCtx).GetAvatar(pathvar.Vars(r)["key"])
		if err != nil {
			writeError(w, r, http.StatusNotFound, "avatar_not_found", "头像不存在。")
			return
		}
		defer file.Close()
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=300")
		http.ServeContent(w, r, "avatar.png", time.Time{}, file)
	}
}
