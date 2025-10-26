package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"instance-controller/internal/events"
	rpc "instance-controller/proto"
)

type ServiceServer struct {
	rpc.UnimplementedServiceServer

	Channels map[string]chan events.WebsocketEvent
}

var Services *ServiceServer = &ServiceServer{
	Channels: map[string]chan events.WebsocketEvent{},
}

func (receiver *ServiceServer) SendEvent(ctx context.Context, event *rpc.Event) (*rpc.SendStatus, error) {
	bytes, err := json.Marshal(events.WebsocketEvent{
		Type:    event.Type,
		Channel: &event.Channel,
		Data:    event.Data,
	})
	if err != nil {
		return nil, err
	}
	fmt.Println("UUID: ", event.Uuid)
	WebsocketHandler.registry.instances[event.Uuid].WriteQueue <- string(bytes)
	return &rpc.SendStatus{}, nil
}

func (receiver *ServiceServer) GetEvents(channel *rpc.EventChannel, stream rpc.Service_GetEventsServer) error {
	receiver.Channels[channel.Name] = make(chan events.WebsocketEvent)

	for {
		message := <-receiver.Channels[channel.Name]

		bytes, err := json.Marshal(message.Data)
		if err != nil {
			return err
		}
		err = stream.Send(&rpc.Event{
			Type:    message.Type,
			Uuid:    message.From,
			Channel: *message.Channel,
			Data:    string(bytes),
		})
		if err != nil {
			return err
		}
	}
}
