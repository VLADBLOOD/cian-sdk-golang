package cian

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/go-querystring/query"
)

// AdsRequest - фильтр запроса информации по объявлениям
type AdsRequest struct {
	Page     int64    `url:"page"`     // Номер страницы выдачи (обязательный)
	PageSize int64    `url:"pageSize"` // Размер страницы выдачи (обязательный)
	Source   string   `url:"source"`   // Источник объявления: "manual" или "upload"
	Statuses []string `url:"statuses"` // Статусы: "inactive", "published", "refusedByModerator", "removedByModerator"
	UserIDs  []int64  `url:"usersIds"` // Список пользователей (сабов)
}

// AdsResponse - ответ API для списка объявлений
type AdsResponse struct {
	TotalCount    int64 `json:"totalCount"`
	Announcements []struct {
		ID           int64  `json:"id"`
		UserID       int64  `json:"userId"`
		Source       string `json:"source"`
		Status       string `json:"status"`
		CreationDate string `json:"creationDate"`
	} `json:"announcements"`
}

type AdsInfoRequest struct {
	OfferIDs []int64 `url:"offerIds"` // Список ID объявлений (обязательный)
}

// AdsInfoResponse - ответ API с детальной информацией по объявлениям
type AdsInfoResponse struct {
	Offers []struct {
		URL       string `json:"url"`
		Title     string `json:"title"`
		Price     string `json:"price"` // строка, т.к. содержит пробелы и символ ₽
		Address   string `json:"address"`
		MainPhoto struct {
			URL     string `json:"url"`
			MiniURL string `json:"miniUrl"`
		} `json:"mainPhoto"`
		ExternalID      string `json:"externalId"`
		PublishedUserID int64  `json:"publishedUserId"`
		ID              int64  `json:"id"`
	} `json:"offers"`
}

// AdsStatsResponse - ответ API со статистикой по 1 объявлению
type AdStatsResponse struct {
	OfferID     int64 `json:"offerId"`
	ViewsByDays []struct {
		Date  string `json:"date"`
		Views int64  `json:"views"`
	} `json:"viewsByDays"`
	PhoneShowsByDays []struct {
		Date       string `json:"date"`
		PhoneShows int64  `json:"phoneShows"`
	} `json:"phoneShowsByDays"`
	AddToFavoritesByDays []struct {
		Date           string `json:"date"`
		AddToFavorites int64  `json:"addToFavorites"`
	} `json:"addToFavoritesByDays"`
}

// GetAds - получить список объявлений.
func (c *Cian) GetAds(ctx context.Context, token string, request *AdsRequest) (*AdsResponse, error) {
	path := "/v2/get-my-offers"

	if request != nil {
		values, err := query.Values(request)
		if err != nil {
			return nil, fmt.Errorf("get ads: не удалось собрать query params: %w", err)
		}
		queryString := values.Encode()
		if queryString != "" {
			path += "?" + queryString
		}
	}

	_res, err := c.get(ctx, token, path, nil)
	if err != nil {
		return nil, err
	}

	res := AdsResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetAdsInfo - получение информации по объявлениям.
func (c *Cian) GetAdsInfo(ctx context.Context, token string, request *AdsInfoRequest) (*AdsInfoResponse, error) {
	path := "/v1/get-my-offers-detail"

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

	_res, err := c.get(ctx, token, path, nil)
	if err != nil {
		return nil, err
	}

	res := AdsInfoResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetAdsStats - получение статистики по объявлениям за период.
func (c *Cian) GetAdStats(ctx context.Context, token string, offerID int64, dateFrom, dateTo string) (*AdStatsResponse, error) {
	_res, err := c.get(ctx, token, "/v1/get-views-statistics-by-days", map[string]string{
		"offerId":  fmt.Sprint(offerID),
		"dateFrom": dateFrom,
		"dateTo":   dateTo,
	})
	if err != nil {
		return nil, err
	}

	res := AdStatsResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
