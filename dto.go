package hfhub

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// CreateSpaceRequest defines the payload for creating a new Space.
type CreateSpaceRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"` // Must be "space"
	SDK      string `json:"sdk"`  // "gradio", "streamlit", "docker", or "static"
	Private  bool   `json:"private"`
	Hardware string `json:"hardware,omitempty"` // e.g., "cpu-basic"
}
