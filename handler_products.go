package main

import (
	"encoding/json"
	"math"
	"net/http"

	"github.com/Fa3zzz/productMS/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerAddProduct(w http.ResponseWriter, r *http.Request) {
	type Parameters struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
		Stock int     `json:"stock"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error decoding json")
		return
	}
	storedPrice := int64(math.Round(params.Price * 100))
	prod, err := apiCfg.DB.AddProduct(r.Context(), database.AddProductParams{
		Name:  params.Name,
		Price: storedPrice,
		Stock: int32(params.Stock),
	})
	if err != nil {
		respondWithError(w, 400, "error in adding product as stock")
		return
	}

	respondWithJson(w, 201, prod)
}

func (apiCfg *apiConfig) handlerGetAllProducts(w http.ResponseWriter, r *http.Request) {
	prods, err := apiCfg.DB.GetAllProducts(r.Context())
	if err != nil {
		respondWithError(w, 400, "error in getting all products")
		return
	}

	respondWithJson(w, 200, prods)
}

func (apiCfg *apiConfig) handlerGetProducByID(w http.ResponseWriter, r *http.Request) {
	prodId := chi.URLParam(r, "product_id")
	prodID, err := uuid.Parse(prodId)
	if err != nil {
		respondWithError(w, 400, "error in rsolving product ID")
		return
	}

	prod, err := apiCfg.DB.GetProductByUUID(r.Context(), prodID)
	if err != nil {
		respondWithError(w, 400, "error in getting th product")
		return
	}

	type ProdResp struct {
		Name  string
		Price float64
		Stock int
	}

	correctPrice := float64(prod.Price) / 100

	respondWithJson(w, 200, ProdResp{
		Name:  prod.Name,
		Price: correctPrice,
		Stock: int(prod.Stock),
	})
}
