package model

type Change struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	Old      any      `json:"oldValue"`
	New      any      `json:"newValue"`
	Children []Change `json:"children,omitempty"`
}
