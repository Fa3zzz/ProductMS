package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/Fa3zzz/productMS/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal(".env file does not exist")
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("could not find DB_URL")
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		log.Fatal("could not find PORT")
	}

	conn, err := sql.Open("pgx", dbUrl)
	if err != nil {
		log.Fatalf("error in opening connection to the database: %v", err.Error())
	}
	err = conn.Ping()
	if err != nil {
		log.Fatal("error in pinging the database")
	}

	apiCfg := apiConfig{
		DB: database.New(conn),
	}

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"LINK"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	healthRouter := chi.NewRouter()
	healthRouter.Get("/health", handlerHealthz)

	prodRouter := chi.NewRouter()
	prodRouter.Post("/add", apiCfg.handlerAddProduct)
	prodRouter.Get("/all", apiCfg.handlerGetAllProducts)
	prodRouter.Get("/{product_id}", apiCfg.handlerGetProducByID)

	router.Mount("/h", healthRouter)
	router.Mount("/products", prodRouter)

	srvr := &http.Server{
		Handler: router,
		Addr:    ":" + portStr,
	}

	log.Printf("Starting server on port %v", portStr)
	err = srvr.ListenAndServe()
	if err != nil {
		log.Fatal("error in starting server")
	}

}
