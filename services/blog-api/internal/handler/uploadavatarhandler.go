// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"errors"
	"io"
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/avatar"
	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func UploadAvatarHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := requireUser(w, r, svcCtx)
		if user == nil {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		multipart, err := r.MultipartReader()
		if err != nil {
			writeError(w, r, http.StatusBadRequest, "invalid_avatar", "请选择一张要上传的图片。")
			return
		}
		part, err := multipart.NextPart()
		if err != nil || part.FormName() != "avatar" || part.FileName() == "" {
			writeError(w, r, http.StatusBadRequest, "invalid_avatar", "请选择一张要上传的图片。")
			return
		}
		data, err := io.ReadAll(io.LimitReader(part, avatar.MaxBytes+1))
		if err != nil || len(data) > avatar.MaxBytes {
			writeError(w, r, http.StatusRequestEntityTooLarge, "avatar_too_large", "头像文件不能超过 900 KiB。")
			return
		}
		if _, err := multipart.NextPart(); err != io.EOF {
			writeError(w, r, http.StatusBadRequest, "invalid_avatar", "每次只能上传一张图片。")
			return
		}
		l := logic.NewUploadAvatarLogic(r.Context(), svcCtx)
		resp, err := l.UploadAvatar(user.ID, data)
		switch {
		case errors.Is(err, avatar.ErrImage):
			writeError(w, r, http.StatusBadRequest, "invalid_avatar", err.Error())
		case errors.Is(err, avatar.ErrBusy):
			writeError(w, r, http.StatusTooManyRequests, "rate_limited", err.Error())
		case err != nil:
			writeAccountError(w, r, err)
		default:
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
