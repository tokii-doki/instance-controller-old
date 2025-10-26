package api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"net/http"
)

func (factory HandlerFactory) WSHandler() gin.HandlerFunc {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	return func(context *gin.Context) {
		uuid := context.GetHeader("uuid")

		if len(uuid) == 0 {
			context.AbortWithError(http.StatusUnauthorized, errors.New("Instance UUID required"))
			return
		}

		instance := factory.registry.GetInstance(uuid)
		if instance == nil {
			context.AbortWithError(http.StatusUnauthorized, errors.New("Instance UUID not recognized"))
			return
		}

		fmt.Println("new WS", uuid, instance)

		conn, err := upgrader.Upgrade(context.Writer, context.Request, nil)
		if err != nil {
			return
		}
		instance.Conn = conn
		factory.registry.StartWS(uuid)
	}
}

func (factory HandlerFactory) RegisterHandler() gin.HandlerFunc {
	return func(context *gin.Context) {
		type Request struct {
			Type    string `json:"type"`
			Address string `json:"address"`
		}
		type Response struct {
			UUID string `json:"uuid"`
		}

		requestBody := &Request{}

		err := context.BindJSON(requestBody)
		if err != nil {
			context.AbortWithError(http.StatusBadRequest, errors.New("Bad request"))
			return
		}

		instance := factory.registry.NewInstance(requestBody.Type, requestBody.Address)

		context.JSONP(http.StatusOK, Response{UUID: instance.UUID})
	}
}
