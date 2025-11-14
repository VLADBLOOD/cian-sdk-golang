package model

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
	OperationID string `json:"operationId"`
	Result      struct {
		TotalCount    int64 `json:"totalCount"`
		Announcements []struct {
			ID           int64  `json:"id"`
			UserID       int64  `json:"userId"`
			Source       string `json:"source"`
			Status       string `json:"status"`
			CreationDate string `json:"creationDate"`
		} `json:"announcements"`
	} `json:"result"`
}

// AdsInfoRequest - запрос на получение детальной информации по объявлениям
type AdsInfoRequest struct {
	OfferIDs []int64 `url:"offerIds"` // Список ID объявлений (обязательный)
}

// AdsInfoResponse - ответ API с детальной информацией по объявлениям
type AdsInfoResponse struct {
	OperationID string `json:"operationId"`
	Result      struct {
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
	} `json:"result"`
}

// AdsStatsRequest - запрос на получение статистики по объявлению
type AdStatsRequest struct {
	OfferID  int64  `url:"offerId"`  // ID объявления (обязательный)
	DateFrom string `url:"dateFrom"` // Дата начала периода (обязательный), формат: YYYY-MM-DD
	DateTo   string `url:"dateTo"`   // Дата окончания периода (обязательный), формат: YYYY-MM-DD
}

// AdsStatsResponse - ответ API со статистикой по 1 объявлению
type AdStatsResponse struct {
	OperationID string `json:"operationId"`
	Result      struct {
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
	} `json:"result"`
}
