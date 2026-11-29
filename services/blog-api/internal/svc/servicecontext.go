// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"github.com/scqwq/myblog/services/interaction-rpc/interaction"
)

type ServiceContext struct {
	Comments interaction.Interaction
}

func NewServiceContext(comments interaction.Interaction) *ServiceContext {
	return &ServiceContext{Comments: comments}
}
