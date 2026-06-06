package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func BodyLimit(limit int64) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, int64(limit))
		ctx.Next()
	}
}
