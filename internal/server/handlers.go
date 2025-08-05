package server

import (
	"go-crud/internal/utils"
	"net/http"
)

func GetHealth(w http.ResponseWriter, r *http.Request) {
	utils.RespondWithMessage(w, http.StatusOK, "Healthy!")
}
