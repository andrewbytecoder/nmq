package network

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// FormOrQuery 获取表单参数或者查询参数
// @Description 优先查询表单参数，如果表单参数为空，则查询查询参数
func FormOrQuery(c *gin.Context, key string) string {

	s := strings.TrimSpace(c.PostForm(key))
	if s != "" {
		return s
	}

	return strings.TrimSpace(c.Query(key))
}

// QueryOrForm 获取查询参数或者表单参数
// @Description 优先查询查询参数，如果查询参数为空，则查询表单参数
func QueryOrForm(c *gin.Context, key string) string {

	s := strings.TrimSpace(c.Query(key))
	if s != "" {
		return s
	}

	return strings.TrimSpace(c.PostForm(key))
}
