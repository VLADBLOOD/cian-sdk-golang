package api

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/VLADBLOOD/cian-sdk-golang/model"
	"github.com/google/go-querystring/query"
)

// ADS - сервис работы с объявлениями CIan.
// Выполняет запросы для получения информации об объявлениях и их статистики.
type Messenger struct {
	client IHttpClient
}

// NewADS - конструктор сервиса объявлений.
func NewMessenger(client IHttpClient) *Messenger {
	return &Messenger{
		client: client,
	}
}

// GetChats - возвращает список чатов.
// Возвращает структуру ChatsResponse или ошибку.
func (m *Messenger) GetChats(
	ctx context.Context,
	request *model.ChatsRequest,
) (*model.ChatsResponse, error) {
	path := "/v1/get-chats"
	response := new(model.ChatsResponse)

	if request != nil {
		values, err := query.Values(request)
		if err != nil {
			return nil, fmt.Errorf("get chats list: не удалось собрать query params: %w", err)
		}
		queryString := values.Encode()
		if queryString != "" {
			path += "?" + queryString
		}
	}

	status, err := m.client.request(ctx, http.MethodGet, path, io.Reader(nil), response)
	if err != nil {
		return response, fmt.Errorf("get chats list: запрос завершился ошибкой: %w", err)
	}

	if status != http.StatusOK {
		return response, fmt.Errorf("get chats list: сервер вернул код %d", status)
	}

	return response, nil
}

// GetChatMessages - возвращает список сообщений по чату.
// Возвращает структуру MessagesResponse или ошибку.
func (m *Messenger) GetChatMessages(
	ctx context.Context, request *model.MessagesRequest) (*model.MessagesResponse, error) {
	path := "/v1/get-messages"
	response := new(model.MessagesResponse)

	if request != nil {
		values, err := query.Values(request)
		if err != nil {
			return nil, fmt.Errorf("get chat messages: не удалось собрать query params: %w", err)
		}
		queryString := values.Encode()
		if queryString != "" {
			path += "?" + queryString
		}
	}

	status, err := m.client.request(ctx, http.MethodGet, path, io.Reader(nil), response)
	if err != nil {
		return response, fmt.Errorf("get chat messages: запрос завершился ошибкой: %w", err)
	}

	if status != http.StatusOK {
		return response, fmt.Errorf("get chat messages: сервер вернул код %d", status)
	}

	return response, nil
}
