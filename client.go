package client

import (
	"context"

	"github.com/VLADBLOOD/cian-sdk-golang/api"
	"github.com/VLADBLOOD/cian-sdk-golang/model"
)

// IAdvertising - интерфейс сервиса объявлений.
// Позволяет получать информацию об объявлениях и их статистику.
type IAdvertising interface {
	GetAds(ctx context.Context, request *model.AdsRequest) (*model.AdsResponse, error)
	GetAdsInfo(ctx context.Context, request *model.AdsInfoRequest) (*model.AdsInfoResponse, error)
	GetAdStats(ctx context.Context, request *model.AdStatsRequest) (*model.AdStatsResponse, error)
}

// ICallTracking - интерфейс сервиса звонков.
// Позволяет получать количество звонков за период.
type ICallTracking interface {
	GetCallsByPeriod(ctx context.Context, request *model.CallsRequest) (*model.CallsResponse, error)
}

// IMessenger - интерфейс сервиса чатов.
// Позволяет получать информацию о чатах и сообщения в них
type IMessenger interface {
	GetChats(ctx context.Context, request *model.ChatsRequest) (*model.ChatsResponse, error)
	GetChatMessages(ctx context.Context, request *model.MessagesRequest) (*model.MessagesResponse, error)
}

// IAuthorization - интерфейс сервиса токенов.
// Позволяет получать и изменять токен аккаунта
type IAuthorization interface {
	GetToken() *string
	SetToken(bearer_token *string)
}

// Client - основной клиент SDK, агрегирует сервисы Cian API.
type Client struct {
	Auth         IAuthorization // Сервис авторизации
	ADS          IAdvertising   // Сервис объявлений
	CallTracking ICallTracking  // Сервис звонков
	Messenger    IMessenger     // Сервис чатов
}

// NewClient - конструктор клиента SDK.
// Создает HTTP-клиент для дальнейших запросов.
func NewClient() (*Client, error) {
	auth := api.NewAuthorization()
	http := api.NewHTTPClient(auth)
	return &Client{
		Auth:         auth,
		ADS:          api.NewADS(http),
		CallTracking: api.NewCallTracking(http),
		Messenger:    api.NewMessenger(http),
	}, nil
}
