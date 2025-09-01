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

	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{
			count: 0,
			want:  0,
		},
		{
			count: 1,
			want:  1,
		},
		{
			count: 2,
			want:  2,
		},
		{
			count: 100,
			want:  100,
		},
	}

	for _, i := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&count="+fmt.Sprint(i.count), nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		cafeAmmount := len(cafeList["moscow"])

		body := strings.TrimSpace(response.Body.String())
		var cafeArr []string

		if body == "" {
			cafeArr = []string{}
		} else {
			cafeArr = strings.Split(body, ",")
		}

		if i.count > cafeAmmount {
			assert.Equal(t, cafeAmmount, len(cafeArr))
		} else {
			assert.Equal(t, i.want, len(cafeArr))
		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{
			search:    "фасоль",
			wantCount: 0,
		},
		{
			search:    "кофе",
			wantCount: 2,
		},
		{
			search:    "вилка",
			wantCount: 1,
		},
	}

	for _, i := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+fmt.Sprint(i.search), nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		cafeArr := strings.SplitSeq(response.Body.String(), ",")

		var count int

		for str := range cafeArr {
			if strings.Contains(strings.ToLower(str), i.search) {
				count++
			}
		}

		assert.Equal(t, i.wantCount, count)
	}

}
