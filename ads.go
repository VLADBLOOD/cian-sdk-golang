package cian

import (
	"context"
	"encoding/json"
	"fmt"
)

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
func (c *Cian) GetAds(ctx context.Context, token string, page, pageSize int64, source string, statuses []string, userIDs []int64) (*AdsResponse, error) {
	_res, err := c.get(ctx, token, "/v2/get-my-offers", map[string]string{
		"page":     fmt.Sprint(page),
		"pageSize": fmt.Sprint(pageSize),
		"source":   source,
		"statuses": fmt.Sprint(statuses),
		"userIds":  fmt.Sprint(userIDs),
	})
	if err != nil {
		return nil, err
	}

	res := AdsResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetAdsInfo - получение информации по объявлениям с возможностью фильтрации.
func (c *Cian) GetAdsInfo(ctx context.Context, token string, offerIDs []int64) (*AdsInfoResponse, error) {
	_res, err := c.get(ctx, token, "/v1/get-my-offers-detail", map[string]string{
		"offerIds": fmt.Sprint(offerIDs),
	})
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
func (c *Cian) GetAdStats(ctx context.Context, token string, offerIDs []int64, dateFrom, dateTo string) (*AdsInfoResponse, error) {
	_res, err := c.get(ctx, token, "/v1/get-views-statistics-by-days", map[string]string{
		"offerIds": fmt.Sprint(offerIDs),
		"dateFrom": dateFrom,
		"dateTo":   dateTo,
	})
	if err != nil {
		return nil, err
	}

	res := AdsInfoResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
