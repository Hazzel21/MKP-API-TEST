// internal/handlers/products.go
package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/nicolas/mkp-api/internal/models"
	"github.com/nicolas/mkp-api/internal/validation"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProductsHandler struct {
	Coll *mongo.Collection
}

func (h *ProductsHandler) Create(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var req struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body tidak valid"})
		return
	}
	if err := validation.ValidateStringLen(req.Name, 2, 100); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name: " + err.Error()})
		return
	}
	if err := validation.ValidatePrice(req.Price); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "price: " + err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	doc := models.Product{Name: req.Name, Price: req.Price}
	res, err := h.Coll.InsertOne(ctx, doc)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	id := res.InsertedID.(primitive.ObjectID)
	doc.ID = id
	writeJSON(w, http.StatusCreated, doc)
}

func (h *ProductsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cur, err := h.Coll.Find(ctx, bson.M{})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer cur.Close(ctx)

	var items []models.Product
	for cur.Next(ctx) {
		var p models.Product
		if err := cur.Decode(&p); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		items = append(items, p)
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ProductsHandler) Detail(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var req struct{ ID string `json:"id"` }
	if err := json.Unmarshal(body, &req); err != nil || req.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID wajib di body"})
		return
	}
	oid, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var p models.Product
	err = h.Coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&p)
	if err == mongo.ErrNoDocuments {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product tidak ditemukan"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *ProductsHandler) Update(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var req struct {
		ID    string   `json:"id"`
		Name  *string  `json:"name,omitempty"`
		Price *float64 `json:"price,omitempty"`
	}
	if err := json.Unmarshal(body, &req); err != nil || req.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID wajib di body"})
		return
	}
	oid, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID tidak valid"})
		return
	}

	update := bson.M{}
	if req.Name != nil {
		if err := validation.ValidateStringLen(*req.Name, 2, 100); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name: " + err.Error()})
			return
		}
		update["name"] = *req.Name
	}
	if req.Price != nil {
		if err := validation.ValidatePrice(*req.Price); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "price: " + err.Error()})
			return
		}
		update["price"] = *req.Price
	}
	if len(update) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tidak ada field untuk diupdate"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := h.Coll.UpdateByID(ctx, oid, bson.M{"$set": update})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if res.MatchedCount == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product tidak ditemukan"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

func (h *ProductsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var req struct{ ID string `json:"id"` }
	if err := json.Unmarshal(body, &req); err != nil || req.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID wajib di body"})
		return
	}
	oid, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := h.Coll.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if res.DeletedCount == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product tidak ditemukan"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}