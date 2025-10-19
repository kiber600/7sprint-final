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

	city := []string{"moscow", "tula"}
	for _, c := range city {
		request := []struct {
			count int
			want  int
		}{{0, 0},
			{1, 1},
			{2, 2},
			{100, len(cafeList[c])},
		}
		for _, v := range request {
			strInt := strconv.Itoa(v.count)

			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/cafe?city="+c+"&count="+strInt, nil)
			handler.ServeHTTP(response, req)
			reqStr := strings.Split(response.Body.String(), ",")

			if v.count > len(cafeList[c]) {
				assert.Equal(t, len(cafeList[c]), len(reqStr))
				require.Equal(t, http.StatusOK, response.Code)
			} else if reqStr[0] == "" {
				reqStr = reqStr[:0]
				require.Equal(t, http.StatusOK, response.Code)
				assert.Equal(t, v.want, len(reqStr))
			} else {
				require.Equal(t, http.StatusOK, response.Code)
				assert.Equal(t, v.want, len(reqStr))
			}
		}

	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+v.search, nil)
		handler.ServeHTTP(response, req)
		count := 0
		str := strings.Split(response.Body.String(), ",")
		for _, recog := range str {
			if strings.Contains(strings.ToLower(recog), v.search) {
				count++
			}
		}
		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.wantCount, count)
	}
}
