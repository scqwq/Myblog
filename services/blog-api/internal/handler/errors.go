package handler

import (
	"net/http"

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

func writeRPCError(w http.ResponseWriter, r *http.Request, err error) {
	s := status.Convert(err)
	switch s.Code() {
	case codes.InvalidArgument:
		writeError(w, r, http.StatusBadRequest, "invalid_comment_request", s.Message())
	case codes.Unavailable:
		writeError(w, r, http.StatusServiceUnavailable, "comments_unavailable", "The comment service is unavailable.")
	case codes.DeadlineExceeded:
		writeError(w, r, http.StatusGatewayTimeout, "comments_timeout", "The comment service timed out.")
	default:
		logx.WithContext(r.Context()).Errorf("comment RPC: %v", err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "Could not process the request.")
	}
}
