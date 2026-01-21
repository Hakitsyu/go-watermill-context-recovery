package main

import (
	"context"

	"github.com/Hakitsyu/go-watermill-context-recovery/messaging"
	"github.com/ThreeDotsLabs/watermill/message"
)

type tenantIdContextKeyType string

const (
	tenantIdContextKey         tenantIdContextKeyType = "tenant_id"
	tenantIdMessageMetadataKey                        = "x-tenant-id"
)

type tenantIdContextRecover struct{}

func NewTenantIdContextRecover() messaging.ContextRecover {
	return &tenantIdContextRecover{}
}

func (t *tenantIdContextRecover) Recover(ctx context.Context, message *message.Message) context.Context {
	return context.WithValue(ctx, tenantIdContextKey, message.Metadata[tenantIdMessageMetadataKey])
}

func (t *tenantIdContextRecover) Pass(ctx context.Context, message *message.Message) {
	tenantId := ctx.Value(tenantIdContextKey)
	if tenantId == nil {
		return
	}

	message.Metadata[tenantIdMessageMetadataKey] = tenantId.(string)
}
