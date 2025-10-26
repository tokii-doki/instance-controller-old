package events

type WebsocketEvent struct {
	Type    string      `json:"type"`
	From    string      `json:"from"`
	Channel *string     `json:"channel"`
	Data    interface{} `json:"data"`
}
