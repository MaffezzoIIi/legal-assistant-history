package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"legal-assistant-history/internal/db"
	"legal-assistant-history/internal/models"

	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/api/conversations/create", SaveConversation).Methods("POST")
	r.HandleFunc("/api/conversations/{cid}/messages", AddMessage).Methods("POST")

	r.HandleFunc("/api/conversations/{id}", GetConversation).Methods("GET")
	r.HandleFunc("/api/conversations/{cid}/messages", GetAllMessagesByConversationCID).Methods("GET")
	r.HandleFunc("/api/conversations", GetAllConversations).Methods("GET")
}

func SaveConversation(w http.ResponseWriter, r *http.Request) {
	var conversation models.ConversationPayload

	fmt.Println("[INFO] Saving conversation...")

	if err := json.NewDecoder(r.Body).Decode(&conversation); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		fmt.Printf("[ERROR] Failed to decode conversation payload: %v\n", err)
		return
	}

	if err := db.SaveConversation(&conversation); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		fmt.Printf("[ERROR] Failed to save conversation: %v\n", err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.ConversationResponse{Cid: conversation.Cid})
}

func AddMessage(w http.ResponseWriter, r *http.Request) {
	var message models.MessagePayload

	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.SaveMessage(&message); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func GetConversation(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cid := vars["cid"]
	conv, err := db.FetchConversationWithMessages(cid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(conv)
}

func GetAllMessagesByConversationCID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cid := vars["cid"]

	messagesResponse, err := db.GetAllMessagesByConversationCID(cid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messagesResponse)
}

func GetAllConversations(w http.ResponseWriter, r *http.Request) {
	conversations, err := db.FetchAllConversations()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(conversations)
}
