package model

// ChatsRequest - запрос на получение списка чатов агента
type ChatsRequest struct {
	ChatCreatedFrom string `url:"chatCreatedFrom"` // Дата и время создания чата (обязательный), начиная с которой выгрузить чаты
	ChatCreatedTill string `url:"chatCreatedTill"` // Дата и время создания чата (обязательный), до которого выгрузить чаты
	EmployeeID      int64  `url:"employeeId"`      // ID сотрудника в Циане
	OrderBy         string `url:"orderBy"`         // Поле для сортировки: "chatId", "createdAt", "updatedAt" (по умолчанию: "updatedAt")
	OrderDir        string `url:"orderDir"`        // Направление сортировки: "asc", "desc" (по умолчанию: "desc")
	Page            int64  `url:"page"`            // Номер страницы (обязательный)
	PageSize        int64  `url:"pageSize"`        // Размер страницы (обязательный)
}

// ChatsResponse - ответ API со списком чатов
type ChatsResponse struct {
	OperationID string `json:"operationId"`
	Result      struct {
		TotalCount int64 `json:"totalCount"`
		Chats      []struct {
			ChatID      int64     `json:"chatId"`
			CreatedAt   string    `json:"createdAt"`
			UpdatedAt   string    `json:"updatedAt"`
			AgentUserID int64     `json:"agentUserId"`
			EntityID    int64     `json:"entityId"`
			Newbuilding *struct { // может быть null
				ID      int64  `json:"id"`
				Name    string `json:"name"`
				Address string `json:"address"`
				URL     string `json:"url"`
			} `json:"newbuilding"`
			Offer struct {
				ID         int64  `json:"id"`
				URL        string `json:"url"`
				UserID     int64  `json:"userId"`
				ExternalID string `json:"externalId"`
			} `json:"offer"`
			Users []struct {
				UserID int64  `json:"userId"`
				Role   string `json:"role"` // "initiator", "opponent", "companion"
			} `json:"users"`
			LastMessage struct {
				MessageID string `json:"messageId"`
				User      struct {
					UserID    int64   `json:"userId"`
					Name      string  `json:"name"`
					FirstName *string `json:"firstName"` // может быть null
					LastName  *string `json:"lastName"`  // может быть null
					Avatar    struct {
						Images struct {
							Small string `json:"small"`
							Big   string `json:"big"`
						} `json:"images"`
					} `json:"avatar"`
				} `json:"user"`
				Direction string `json:"direction"` // "in", "out"
				Content   struct {
					Text   string `json:"text"`
					Offers []struct {
						RealtyOfferID     int64    `json:"realtyOfferId"`
						URL               string   `json:"url"`
						PhotoURLs         []string `json:"photoUrls"`
						FormattedAddress  string   `json:"formattedAddress"`
						FormattedInfo     string   `json:"formattedInfo"`
						FormattedPrice    string   `json:"formattedPrice"`
						FormattedOldPrice string   `json:"formattedOldPrice"`
					} `json:"offers"`
					Files []struct {
						FileID   string `json:"fileId"`
						Name     string `json:"name"`
						MimeType string `json:"mimeType"`
					} `json:"files"` // может быть null
				} `json:"content"`
				CreatedAt string `json:"createdAt"`
			} `json:"lastMessage"`
		} `json:"chats"`
	} `json:"result"`
}

// MessagesRequest - запрос на получение сообщений в чате
type MessagesRequest struct {
	ChatID   int64 `url:"chatId"`   // ID чата (обязательный)
	Page     int64 `url:"page"`     // Номер страницы (обязательный)
	PageSize int64 `url:"pageSize"` // Количество сообщений на странице (обязательный, 1–100)
	ReadChat bool  `url:"readChat"` // Пометить чат как прочитанный (по умолчанию true)
}

// MessagesResponse - ответ API со списком сообщений в чате
type MessagesResponse struct {
	OperationID string `json:"operationId"`
	Result      struct {
		ChatID     int64 `json:"chatId"`
		TotalCount int64 `json:"totalCount"`
		Messages   []struct {
			MessageID string `json:"messageId"`
			UserID    int64  `json:"userId"`
			Direction string `json:"direction"` // "in", "out"
			Content   struct {
				Text   string `json:"text"`
				Offers []struct {
					RealtyOfferID     int64    `json:"realtyOfferId"`
					URL               string   `json:"url"`
					PhotoURLs         []string `json:"photoUrls"`
					FormattedAddress  string   `json:"formattedAddress"`
					FormattedInfo     string   `json:"formattedInfo"`
					FormattedPrice    string   `json:"formattedPrice"`
					FormattedOldPrice string   `json:"formattedOldPrice"`
				} `json:"offers"`
				Files []struct {
					FileID   string `json:"fileId"`
					Name     string `json:"name"`
					MimeType string `json:"mimeType"`
				} `json:"files"` // может быть null
			} `json:"content"`
			CreatedAt string `json:"createdAt"`
		} `json:"messages"`
		Users []struct {
			UserID    int64   `json:"userId"`
			Name      string  `json:"name"`
			FirstName *string `json:"firstName"` // может быть null
			LastName  *string `json:"lastName"`  // может быть null
			Avatar    struct {
				Images struct {
					Small string `json:"small"`
					Big   string `json:"big"`
				} `json:"images"`
			} `json:"avatar"`
		} `json:"users"`
	} `json:"result"`
}
