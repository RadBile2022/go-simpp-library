package utils

import (
	"context"

	"gorm.io/gorm"
)

type contextKey string

const ctxGormTrx contextKey = "gorm_trx"

func AddGormTrxToContext(ctx context.Context, trx *gorm.DB) context.Context {
	return context.WithValue(ctx, ctxGormTrx, trx)
}

func GetGormTrxFromContext(ctx context.Context) *gorm.DB {
	trx, ok := ctx.Value(ctxGormTrx).(*gorm.DB)
	if !ok {
		return nil
	}
	return trx
}
