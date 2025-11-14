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
type ADS struct {
	client IHttpClient
}

// NewADS - конструктор сервиса объявлений.
func NewADS(client IHttpClient) *ADS {
	return &ADS{
		client: client,
	}
}

// GetAdsInfo - получение информации по объявлениям с возможностью фильтрации.
// Возвращает структуру AdsInfoResponse или ошибку.
func (a *ADS) GetAds(ctx context.Context, request *model.AdsRequest) (*model.AdsResponse, error) {
	path := "/v2/get-my-offers"
	response := new(model.AdsResponse)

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

	status, err := a.client.request(ctx, http.MethodGet, path, io.Reader(nil), response)
	if err != nil {
		return response, fmt.Errorf("get ads: запрос завершился ошибкой: %w", err)
	}

	if status != http.StatusOK {
		return response, fmt.Errorf("get ads: сервер вернул код %d", status)
	}

	return response, nil
}

// GetAdsStats - получение статистики по объявлениям за период.
// Возвращает структуру AdsStatsResponse или ошибку.
func (a *ADS) GetAdsInfo(ctx context.Context, request *model.AdsInfoRequest) (*model.AdsInfoResponse, error) {
	path := "/v1/get-my-offers-detail"
	response := new(model.AdsInfoResponse)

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

	status, err := a.client.request(ctx, http.MethodGet, path, io.Reader(nil), response)
	if err != nil {
		return response, fmt.Errorf("get ads info: запрос завершился ошибкой: %w", err)
	}

	if status != http.StatusOK {
		return response, fmt.Errorf("get ads info: сервер вернул код %d", status)
	}

	return response, nil
}

// GetAdsStats - получение статистики по объявлениям за период.
// Возвращает структуру AdsStatsResponse или ошибку.
func (a *ADS) GetAdStats(ctx context.Context, request *model.AdStatsRequest) (*model.AdStatsResponse, error) {
	path := "/v1/get-views-statistics-by-days"
	response := new(model.AdStatsResponse)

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

	status, err := a.client.request(ctx, http.MethodGet, path, io.Reader(nil), response)
	if err != nil {
		return response, fmt.Errorf("get ads info: запрос завершился ошибкой: %w", err)
	}

	if status != http.StatusOK {
		return response, fmt.Errorf("get ads info: сервер вернул код %d", status)
	}

	return response, nil
}
