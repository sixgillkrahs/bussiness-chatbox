package controllers

import "github.com/gin-gonic/gin"

type BaseController struct{}

func (b *BaseController) HandleRequest(
	c *gin.Context,
	action func() (any, error),
) {
	result, err := action()

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"data":    result,
	})
}
