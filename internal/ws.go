package internal

import (
	"encoding/json"
	"fmt"
	"instance-controller/internal/events"
	"time"
)

type WSHandler struct {
	registry *Registry
}

type AddServer struct {
	Address string `json:"address"`
	UUID    string `json:"uuid"`
}

type DelServer struct {
	UUID string `json:"uuid"`
}

var WebsocketHandler *WSHandler

func NewWSHandler(registry *Registry) *WSHandler {
	handler := &WSHandler{
		registry: registry,
	}

	return handler
}

func (wsHandler *WSHandler) Broadcast(instanceType string, data interface{}) {
	fmt.Println(instanceType, data)
	for _, instance := range wsHandler.registry.instances {
		if instance.Type != instanceType {
			continue
		}

		message, err := json.Marshal(data)
		if err != nil {
			return
		}
		instance.WriteQueue <- string(message)
	}
}

func (wsHandler *WSHandler) Run() {
	for {
		select {
		case instance := <-wsHandler.registry.wsInit:
			instance.WSHandler = wsHandler
			instance.lastSeen = time.Now()

			go instance.Read()
			go instance.Write()
			go instance.Ping()

			if instance.Type == "proxy" {
				continue
			}
			websocketMessage := &events.WebsocketEvent{
				Type: "add_server",
				Data: AddServer{UUID: instance.UUID, Address: instance.Address},
			}
			wsHandler.Broadcast("proxy", websocketMessage)
		default:
			continue
		}
	}
}
