// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/logic"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/blog-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const maxCommentRequestBytes = 16 << 10

func CreateCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateCommentRequest
		if err := httpx.ParsePath(r, &req); err != nil {
			writeError(w, r, http.StatusBadRequest, "invalid_slug", "An article slug is required.")
			return
		}
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			writeError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "Send application/json.")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxCommentRequestBytes)
		decoder := json.NewDecoder(r.Body)
		var payload map[string]json.RawMessage
		if err := decoder.Decode(&payload); err != nil {
			writeDecodeError(w, r, err)
			return
		}
		if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
			writeDecodeError(w, r, err)
			return
		}
		var author, body *string
		if len(payload) != 2 ||
			json.Unmarshal(payload["author"], &author) != nil || author == nil ||
			json.Unmarshal(payload["body"], &body) != nil || body == nil {
			writeDecodeError(w, r, nil)
			return
		}
		req.Author, req.Body = *author, *body

		l := logic.NewCreateCommentLogic(r.Context(), svcCtx)
		resp, err := l.CreateComment(&req)
		if err != nil {
			writeRPCError(w, r, err)
			return
		}
		httpx.WriteJsonCtx(r.Context(), w, http.StatusCreated, resp)
	}
}

func writeDecodeError(w http.ResponseWriter, r *http.Request, err error) {
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		writeError(w, r, http.StatusRequestEntityTooLarge, "body_too_large", "The JSON body exceeds 16 KiB.")
		return
	}
	writeError(w, r, http.StatusBadRequest, "invalid_json", "Send one JSON object with author and body.")
}
