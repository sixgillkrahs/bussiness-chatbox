package middlewares

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestId() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		requestId := ctx.GetHeader("X-Request-Id")

		if requestId == "" {
			requestId = uuid.New().String()
		}

		newCtx := context.WithValue(
			ctx.Request.Context(),
			"requestId",
			requestId,
		)

		ctx.Request = ctx.Request.WithContext(newCtx)

		ctx.Next()
	}
}
