package internal

import (
	"github.com/wailsapp/wails"
)

const (
	alertError = "error"
)

type (
	emitter struct {
		toSend chan event
	}

	event struct {
		name string
		data map[string]interface{}
	}
)

func NewEmitter() *emitter {
	return &emitter{
		toSend: make(chan event),
	}
}

func (e *emitter) WailsInit(runtime *wails.Runtime) error {

	go func() {
		for {
			select {
			case event := <-e.toSend:
				runtime.Events.Emit(event.name, event.data)
			}
		}
	}()

	return nil
}

func (e emitter) AlertNotification(message, typ string) event {
	return event{
		name: "alert",
		data: map[string]interface{}{
			"message": message,
			"type":    typ,
		},
	}
}
