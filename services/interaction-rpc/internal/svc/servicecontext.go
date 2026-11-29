package svc

import "github.com/scqwq/myblog/services/interaction-rpc/internal/model"

type ServiceContext struct {
	Comments model.CommentRepository
}

func NewServiceContext(comments model.CommentRepository) *ServiceContext {
	return &ServiceContext{Comments: comments}
}
