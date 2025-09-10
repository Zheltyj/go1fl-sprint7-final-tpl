package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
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

	for city := range cafeList {
		requests := []struct {
			count int
			want  int
		}{
			{0, 0},
			{1, 1},
			{2, 2},
			{100, min(100, len(cafeList[city]))},
		}
		for _, v := range requests {
			response := httptest.NewRecorder()
			reqTarget := fmt.Sprintf("/cafe?city=%s&count=%s", city, strconv.Itoa(v.count))
			req := httptest.NewRequest("GET", reqTarget, nil)
			handler.ServeHTTP(response, req)
			assert.Equal(t, http.StatusOK, response.Code)

			if response.Body.String() == "" {
				assert.Equal(t, v.want, 0)
			} else {
				responseBody := strings.Split(strings.TrimSpace(response.Body.String()), ",")
				actualCount := len(responseBody)
				assert.Equal(t, v.want, actualCount)
			}

		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		reqTarget := fmt.Sprintf("/cafe?city=%s&search=%s", "moscow", v.search)
		req := httptest.NewRequest("GET", reqTarget, nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		if response.Body.String() == "" {
			assert.Equal(t, v.wantCount, 0)
		} else {
			responseBody := strings.Split(strings.TrimSpace(response.Body.String()), ",")
			for _, c := range responseBody {
				strings.Contains(strings.ToUpper(c), strings.ToUpper(v.search))
			}
			actualCount := len(responseBody)
			assert.Equal(t, v.wantCount, actualCount)
		}
	}
}
