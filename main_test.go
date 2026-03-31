package main

import (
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
	city := "moscow"

	// проверяем разные значения count
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(100, len(cafeList[city]))},
	}

	for _, tc := range requests {
		// делаем запрос
		req := httptest.NewRequest(
			"GET",
			"/cafe?city="+city+"&count="+strconv.Itoa(tc.count),
			nil,
		)
		resp := httptest.NewRecorder()

		handler.ServeHTTP(resp, req)

		// сначала проверяем, что всё ок
		require.Equal(t, http.StatusOK, resp.Code)

		// берём тело ответа
		body := strings.TrimSpace(resp.Body.String())

		// если пусто значит 0 кафе
		var cafes []string
		if body == "" {
			cafes = []string{}
		} else {
			// иначе делим строку по запятой
			cafes = strings.Split(body, ",")
		}

		// сравниваем количество
		assert.Len(t, cafes, tc.want)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	// проверяем поиск по подстроке
	requests := []struct {
		search string
		want   int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tc := range requests {
		req := httptest.NewRequest(
			"GET",
			"/cafe?city=moscow&search="+tc.search,
			nil,
		)
		resp := httptest.NewRecorder()

		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code)

		body := strings.TrimSpace(resp.Body.String())

		var cafes []string
		if body == "" {
			cafes = []string{}
		} else {
			cafes = strings.Split(body, ",")
		}

		// проверяем количество найденных
		assert.Len(t, cafes, tc.want)

		// дополнительно убеждаемся, что каждое кафе реально содержит строку поиска
		for _, c := range cafes {
			assert.True(
				t,
				strings.Contains(
					strings.ToLower(c),
					strings.ToLower(tc.search),
				),
			)
		}
	}
}
