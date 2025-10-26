package internal

import (
	"github.com/lithammer/shortuuid/v4"
)

type Registry struct {
	instances map[string]*Instance

	wsInit chan *Instance
}

func NewRegistry() *Registry {
	registry := &Registry{
		instances: make(map[string]*Instance),
		wsInit:    make(chan *Instance),
	}

	return registry
}

func (registry Registry) NewInstance(instanceType string, address string) *Instance {
	uuid := shortuuid.New()
	instance := &Instance{
		UUID:       uuid,
		Address:    address,
		Type:       instanceType,
		stop:       false,
		WriteQueue: make(chan string),
	}

	registry.instances[uuid] = instance
	return instance
}

func (registry Registry) GetInstance(uuid string) *Instance {
	if _, ok := registry.instances[uuid]; !ok {
		return nil
	}
	return registry.instances[uuid]
}

func (registry Registry) StartWS(uuid string) {
	registry.wsInit <- registry.instances[uuid]
}
