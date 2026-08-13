package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Item struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name      string             `json:"name" bson:"name"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
}

type ItemsHandler struct {
	Collection *mongo.Collection
}

func (h *ItemsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.list(w, r)
	case http.MethodPost:
		h.create(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *ItemsHandler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	cursor, err := h.Collection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, "failed to list items", http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	items := make([]Item, 0)
	if err := cursor.All(ctx, &items); err != nil {
		http.Error(w, "failed to decode items", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

type createItemRequest struct {
	Name string `json:"name"`
}

func (h *ItemsHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	item := Item{
		Name:      req.Name,
		CreatedAt: time.Now().UTC(),
	}

	result, err := h.Collection.InsertOne(r.Context(), item)
	if err != nil {
		http.Error(w, "failed to create item", http.StatusInternalServerError)
		return
	}

	id, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		http.Error(w, "failed to create item", http.StatusInternalServerError)
		return
	}
	item.ID = id

	writeJSON(w, http.StatusCreated, item)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
