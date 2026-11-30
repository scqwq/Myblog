package handler

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/account"
	"github.com/scqwq/myblog/services/blog-api/internal/model"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const sessionCookieName = "myblog_session"
const maxRequestBytes = 16 << 10

func APIProtection(next http.HandlerFunc) http.HandlerFunc {
	origin := http.NewCrossOriginProtection()
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if err := origin.Check(r); err != nil {
			writeError(w, r, http.StatusForbidden, "cross_origin_request", "请从博客页面提交此请求。")
			return
		}
		next(w, r)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "请发送 application/json。")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeDecodeError(w, r, err)
		return false
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		writeDecodeError(w, r, err)
		return false
	}
	return true
}

func writeDecodeError(w http.ResponseWriter, r *http.Request, err error) {
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		writeError(w, r, http.StatusRequestEntityTooLarge, "body_too_large", "请求正文不能超过 16 KiB。")
		return
	}
	writeError(w, r, http.StatusBadRequest, "invalid_json", "请检查提交的字段。")
}

func readCommentPath(w http.ResponseWriter, r *http.Request, req any) bool {
	if err := httpx.ParsePath(r, req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_comment_request", "文章标识或评论编号无效。")
		return false
	}
	return true
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setSessionCookie(w http.ResponseWriter, value string, maxAge int, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: value, Path: "/api/",
		MaxAge: maxAge, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func requireUser(w http.ResponseWriter, r *http.Request, svcCtx *svc.ServiceContext) *model.User {
	token := sessionToken(r)
	if token == "" {
		writeAccountError(w, r, account.ErrSession)
		return nil
	}
	user, err := svcCtx.Accounts.User(r.Context(), token)
	if err != nil {
		writeAccountError(w, r, err)
		return nil
	}
	return user
}
