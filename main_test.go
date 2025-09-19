package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	TotalcafeList := len(cafeList[city])

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: TotalcafeList},
	}
	for _, v := range requests {
		t.Run(fmt.Sprintf("count=%d", v.count), func(t *testing.T) {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?count=%d&city=%s", v.count, city), nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code, "status code")

			body := strings.TrimSpace(response.Body.String())

			if v.want == 0 {
				assert.Empty(t, body)
				return
			}
			cafes := strings.Split(body, ",")
			assert.Len(t, cafes, v.want)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		search string
		want   int
	}{
		{search: "фасоль", want: 0},
		{search: "кофе", want: 2},
		{search: "вилка", want: 1},
	}

	for _, v := range requests {
		t.Run(fmt.Sprintf("search=%s", v.search), func(t *testing.T) {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%s&search=%s", city, v.search), nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code, "status code")
			body := strings.TrimSpace(response.Body.String())
			if v.want == 0 {
				assert.Empty(t, body)
				return
			}
			cafes := strings.Split(body, ",")
			assert.Len(t, cafes, v.want)

			for _, cafe := range cafes {
				assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)))
			}
		})
	}
}
