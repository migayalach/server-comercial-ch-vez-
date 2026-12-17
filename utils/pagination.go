package utils

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
)

type PaginationInfo struct {
	Total int     `json:"total"`
	Pages int     `json:"pages"`
	Next  *string `json:"next"`
	Prev  *string `json:"prev"`
}

type PaginatedResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Info    PaginationInfo `json:"info"`
	Results interface{}    `json:"results"`
}

type Int_InfoResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Info    interface{} `json:"info"`
}

func GetPagination(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return page, limit
}

func PaginatedJSONResponse(
	w http.ResponseWriter,
	r *http.Request,
	message string,
	results interface{},
	total int,
	page int,
	limit int,
) {
	if limit < 1 {
		limit = 10
	}

	pages := int(math.Ceil(float64(total) / float64(limit)))

	var next *string
	var prev *string

	if page < pages {
		url := r.URL.Path + "?page=" + strconv.Itoa(page+1) + "&limit=" + strconv.Itoa(limit)
		next = &url
	}

	if page > 1 && page <= pages {
		url := r.URL.Path + "?page=" + strconv.Itoa(page-1) + "&limit=" + strconv.Itoa(limit)
		prev = &url
	}

	response := PaginatedResponse{
		Success: true,
		Message: message,
		Info: PaginationInfo{
			Total: total,
			Pages: pages,
			Next:  next,
			Prev:  prev,
		},
		Results: results,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func InfoJSONResponse(w http.ResponseWriter, message string, info interface{}) {
	response := Int_InfoResponse{
		Success: true,
		Message: message,
		Info:    info,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
