package api

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/VLADBLOOD/cian-sdk-golang/model"
	"github.com/google/go-querystring/query"
)

// ADS - сервис работы с объявлениями Cian.
// Выполняет запросы для получения информации об объявлениях и их статистики.
type CallTracking struct {
	client IHttpClient
}

// NewADS - конструктор сервиса объявлений.
func NewCallTracking(client IHttpClient) *CallTracking {
	return &CallTracking{
		client: client,
	}
}

// GetCallsByPeriod - возвращает звонки за период.
// Возвращает структуру CallsResponse или ошибку.
func (c *CallTracking) GetCallsByPeriod(
	ctx context.Context,
	request *model.CallsRequest,
) (*model.CallsResponse, error) {
	path := "/v2/get-calls-report"
	response := new(model.CallsResponse)

	if request != nil {
		values, err := query.Values(request)
		if err != nil {
			return nil, fmt.Errorf("get ads info: не удалось собрать query params: %w", err)
		}
		queryString := values.Encode()
		if queryString != "" {
			path += "?" + queryString
		}
	}

	status, err := c.client.request(ctx, http.MethodGet, path, io.Reader(nil), response)
	if err != nil {
		return response, fmt.Errorf("get calls by period: запрос завершился ошибкой: %w", err)
	}

	// TODO: централизованный обработчик кодов ответа
	if status != http.StatusOK {
		return response, fmt.Errorf("get calls by period: сервер вернул код %d", status)
	}

	return response, nil
}
