// main.go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/nicolas/mkp-api/internal/db"
	"github.com/nicolas/mkp-api/internal/handlers"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	postgresDSN := os.Getenv("POSTGRES_DSN")
	mongoURI := os.Getenv("MONGO_URI")
	mongoDB := os.Getenv("MONGO_DB")
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	// Postgres
	pg, err := db.NewPostgres(postgresDSN)
	if err != nil {
		log.Fatal("Postgres error: ", err)
	}
	defer pg.Close()

	// Mongo
	mc, err := db.NewMongo(mongoURI)
	if err != nil {
		log.Fatal("Mongo error: ", err)
	}
	defer mc.Disconnect(nil)
	var productsColl *mongo.Collection = mc.Database(mongoDB).Collection("products")

	usersHandler := &handlers.UsersHandler{DB: pg}
	productsHandler := &handlers.ProductsHandler{Coll: productsColl}

	http.HandleFunc("/users/create", usersHandler.Create)
	http.HandleFunc("/users/list", usersHandler.List)
	http.HandleFunc("/users/detail", usersHandler.Detail)
	http.HandleFunc("/users/update", usersHandler.Update)
	http.HandleFunc("/users/delete", usersHandler.Delete)

	http.HandleFunc("/product/create", productsHandler.Create)
	http.HandleFunc("/product/list", productsHandler.List)
	http.HandleFunc("/product/detail", productsHandler.Detail)
	http.HandleFunc("/product/update", productsHandler.Update)
	http.HandleFunc("/product/delete", productsHandler.Delete)

	log.Println("Server running on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}