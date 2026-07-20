package main

import (
	"log"
	"net/http"

	"github.com/rudsonalves/go-list/internal/shared/middleware"
)

// func createUser(w http.ResponseWriter, r *http.Request) error {
// 	_, err := w.Write([]byte("create user"))
// 	if err != nil {
// 		log.Printf(
// 			"erro ao escrever resposta: request_id=%s error=%v",
// 			middleware.GetRequestID(r),
// 			err,
// 		)
// 	}

// 	return nil
// }

func listUsers(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("list users"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}

	return nil
}

func getUser(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("get user"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}

	return nil
}

func updateUser(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("update user"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}

	return nil
}

func deleteUser(w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte("delete user"))
	if err != nil {
		log.Printf(
			"erro ao escrever resposta: request_id=%s error=%v",
			middleware.GetRequestID(r),
			err,
		)
	}

	return nil
}
