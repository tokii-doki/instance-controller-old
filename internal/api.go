package internal

import "github.com/gin-gonic/gin"

type APIHandler struct {
	engine *gin.Engine
}

func NewAPIHandler(engine *gin.Engine) *APIHandler {
	handler := &APIHandler{
		engine: engine,
	}

	return handler
}

func (receiver APIHandler) Register(method string, path string, handler gin.HandlerFunc) error {
	receiver.engine.Handle(method, path, handler)
	return nil
}
