package main

import (
	"log"
	"net/http"

	"github.com/rudsonalves/go-list/internal/shared/middleware"
)

func createItem(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("create item"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}

func getItem(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("get item"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}

func updateItem(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("update item"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}

func deleteItem(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("delete item"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}
