package handler

import (
	"errors"
	"net/http"

	"github.com/scqwq/myblog/services/blog-api/internal/account"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, r *http.Request, httpStatus int, code, message string) {
	httpx.WriteJsonCtx(r.Context(), w, httpStatus, errorResponse{Code: code, Message: message})
}

func writeAccountError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, account.ErrEmail), errors.Is(err, account.ErrPassword), errors.Is(err, account.ErrProfile):
		writeError(w, r, http.StatusBadRequest, "invalid_account_request", err.Error())
	case errors.Is(err, account.ErrAppearance):
		writeError(w, r, http.StatusBadRequest, "invalid_appearance", err.Error())
	case errors.Is(err, account.ErrCode):
		writeError(w, r, http.StatusBadRequest, "invalid_verification_code", err.Error())
	case errors.Is(err, account.ErrSession):
		writeError(w, r, http.StatusUnauthorized, "login_required", err.Error())
	case errors.Is(err, account.ErrCredentials):
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", err.Error())
	case errors.Is(err, account.ErrTooSoon):
		writeError(w, r, http.StatusTooManyRequests, "rate_limited", err.Error())
	case errors.Is(err, account.ErrMail):
		writeError(w, r, http.StatusBadGateway, "mail_unavailable", err.Error())
	case errors.Is(err, account.ErrUnavailable):
		writeError(w, r, http.StatusServiceUnavailable, "account_unavailable", err.Error())
	default:
		logx.WithContext(r.Context()).Errorf("account request failed: %T", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "暂时无法处理请求。")
	}
}

func writeRPCError(w http.ResponseWriter, r *http.Request, err error) {
	s := status.Convert(err)
	switch s.Code() {
	case codes.InvalidArgument:
		writeError(w, r, http.StatusBadRequest, "invalid_comment_request", s.Message())
	case codes.NotFound:
		writeError(w, r, http.StatusNotFound, "comment_not_found", s.Message())
	case codes.PermissionDenied:
		writeError(w, r, http.StatusServiceUnavailable, "comments_unavailable", "评论服务暂时无法写入。")
	case codes.Unavailable:
		writeError(w, r, http.StatusServiceUnavailable, "comments_unavailable", "评论服务暂不可用。")
	case codes.DeadlineExceeded:
		writeError(w, r, http.StatusGatewayTimeout, "comments_timeout", "评论服务响应超时。")
	default:
		logx.WithContext(r.Context()).Errorf("comment RPC: %v", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "暂时无法处理请求。")
	}
}
