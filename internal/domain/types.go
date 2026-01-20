package domain

// EpgData A new data bundle with EPG updates
type EpgData struct {
	Channels *[]EpgChannel `json:"channels,omitempty"`
	Items    *[]EpgEvent   `json:"items,omitempty"`
}

// Channel information
type EpgChannel struct {
	// Id ID of the channel in the EPG
	Id string `json:"id"`

	// Name Human-readable name of the channel
	Name string `json:"name"`
}

// Event that happens on channel (mostly, a tv programme)
type EpgEvent struct {
	Channel              string                 `json:"channel"`
	EventId              int64                  `json:"event_id"`
	Payload              *string                `json:"payload,omitempty"`
	StartUt              int64                  `json:"start_ut"`
	StopUt               int64                  `json:"stop_ut"`
	AdditionalProperties map[string]interface{} `json:"-"`
}
