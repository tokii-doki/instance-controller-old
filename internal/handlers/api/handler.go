package api

import "instance-controller/internal"

type HandlerFactory struct {
	registry *internal.Registry
}

func NewHandlerFactory(registry *internal.Registry) *HandlerFactory {
	return &HandlerFactory{registry: registry}
}
