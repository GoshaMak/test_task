package handler

import "github.com/gin-gonic/gin"

func FormErrorResponse(code int, msg string) (int, gin.H) {
	return code, gin.H{
		"error": gin.H{
			"code":    code,
			"message": msg,
		},
	}
}
