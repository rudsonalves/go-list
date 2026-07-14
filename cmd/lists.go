package main

import (
	"log"
	"net/http"

	"github.com/rudsonalves/go-list/internal/shared/middleware"
)

func listLists(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("list lists"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}

func createList(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("create list"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}

func getList(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("get list"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}

func updateList(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("update list"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}

func deleteList(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("delete list"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}
	return nil
}
