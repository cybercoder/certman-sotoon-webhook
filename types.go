package main

type JSONPatchOperation struct {
	Op    string      `json:"op"`
	Path  string      `json:"path"`
	Value interface{} `json:"value,omitempty"`
}

type TXTRecord struct {
	TXT string `json:"TXT"`
	TTL int    `json:"TTL,omitempty"`
}
