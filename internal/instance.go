package internal

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"instance-controller/internal/events"
	"log"
	"time"
)

type Instance struct {
	UUID     string
	Address  string
	Type     string
	lastSeen time.Time
	stop     bool

	WriteQueue chan string
	WSHandler  *WSHandler
	Conn       *websocket.Conn
}

func (instance *Instance) Ping() {
	for {
		if instance.stop {
			return
		}

		if instance.Type == "proxy" {
			continue
		}

		if time.Now().Sub(instance.lastSeen).Seconds() > 2 {
			websocketMessage := events.WebsocketEvent{
				Type: "del_server",
				Data: DelServer{UUID: instance.UUID},
			}
			instance.WSHandler.Broadcast("proxy", websocketMessage)
			return
		}
	}
}

func (instance *Instance) Read() {
	for {
		_, message, err := instance.Conn.ReadMessage()
		if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
			instance.stop = true

			websocketMessage := events.WebsocketEvent{
				Type: "del_server",
				Data: DelServer{UUID: instance.UUID},
			}
			instance.WSHandler.Broadcast("proxy", websocketMessage)
			return
		}
		if err != nil {
			fmt.Println(err)
			return
		}

		event := events.WebsocketEvent{}
		if err = json.Unmarshal(message, &event); err != nil {
			fmt.Println(err)
			return
		}

		if event.Channel != nil {
			if _, ok := Services.Channels[*event.Channel]; ok {
				Services.Channels[*event.Channel] <- event
			}
		}

		switch event.Type {
		case "ping":
			instance.lastSeen = time.Now()
			break
		default:
			break
		}
	}
}

func (instance *Instance) Write() {
	for {
		message := <-instance.WriteQueue

		err := instance.Conn.WriteMessage(websocket.TextMessage, []byte(message))
		if err != nil {
			log.Println(err)
			return
		}

		if instance.stop {
			return
		}
	}
}
