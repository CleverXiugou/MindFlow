package api

import (
	"encoding/json"
	"net/http"

	"github.com/CleverXiugou/MindFlow/llm"
	"github.com/CleverXiugou/MindFlow/model"
)

func HandleChat(client *llm.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.ChatRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if req.Message == "" {
			http.Error(w, "Message cannot be empty", http.StatusBadRequest)
			return
		}

		answer, err := client.Call(req.Message)
		if err != nil {
			http.Error(w, "LLM request failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		resp := model.ChatResponse{
			SessionID: req.SessionID,
			Reply:     answer,
			Status:    "success",
		}

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			return
		}
	}

}
