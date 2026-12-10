package storage

import (
	"crypto/subtle"

	"storage/app/modules/net/httpx"
	"storage/app/utils/base"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"
)

type Controller struct {
	tracer trace.Tracer
	svc    *Service
	cli    *httpx.Client
}

func newController(trace trace.Tracer, svc *Service) *Controller {
	return &Controller{
		tracer: trace,
		svc:    svc,
		cli:    httpx.NewClient(),
	}
}

// RequireAPIKey rejects requests without a matching X-API-Key header.
func (c *Controller) RequireAPIKey(ctx *gin.Context) {
	if subtle.ConstantTimeCompare([]byte(ctx.GetHeader("X-API-Key")), []byte(c.svc.Val.ApiKey)) != 1 {
		base.Unauthorized(ctx, "unauthorized", nil)
		ctx.Abort()
		return
	}
	ctx.Next()
}
