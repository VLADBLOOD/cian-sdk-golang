package cian

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func writeBaseResponse(w http.ResponseWriter, status int, result interface{}) {
	b, _ := json.Marshal(result)
	resp := struct {
		OperationID string          `json:"operationId"`
		Result      json.RawMessage `json:"result"`
	}{"op", json.RawMessage(b)}
	body, _ := json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

func newTestClient(ts *httptest.Server) *Cian {
	u, _ := url.Parse(ts.URL)
	return &Cian{Client: ts.Client(), BaseURL: u}
}

func TestMessenger_GetChatsAndMessages(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/get-chats":
			writeBaseResponse(w, http.StatusOK, ChatsResponse{TotalCount: 1, Chats: []struct {
				ChatID      int64  `json:"chatId"`
				CreatedAt   string `json:"createdAt"`
				UpdatedAt   string `json:"updatedAt"`
				AgentUserID int64  `json:"agentUserId"`
				EntityID    int64  `json:"entityId"`
				Newbuilding *struct {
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
					Role   string `json:"role"`
				} `json:"users"`
				LastMessage struct {
					MessageID string `json:"messageId"`
					User      struct {
						UserID    int64   `json:"userId"`
						Name      string  `json:"name"`
						FirstName *string `json:"firstName"`
						LastName  *string `json:"lastName"`
						Avatar    struct {
							Images struct {
								Small string `json:"small"`
								Big   string `json:"big"`
							} `json:"images"`
						} `json:"avatar"`
					} `json:"user"`
					Direction string `json:"direction"`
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
						} `json:"files"`
					} `json:"content"`
					CreatedAt string `json:"createdAt"`
				} `json:"lastMessage"`
			}{
				{
					ChatID:    123,
					CreatedAt: "2020-01-01",
					UpdatedAt: "2020-01-02",
					AgentUserID: 1,
					EntityID: 2,
					Newbuilding: nil,
					Offer: struct {
						ID         int64  `json:"id"`
						URL        string `json:"url"`
						UserID     int64  `json:"userId"`
						ExternalID string `json:"externalId"`
					}{ID: 1, URL: "u", UserID: 2, ExternalID: "ext"},
					Users: []struct {
						UserID int64  `json:"userId"`
						Role   string `json:"role"`
					}{
						{UserID: 3, Role: "initiator"},
					},
					LastMessage: struct {
						MessageID string `json:"messageId"`
						User      struct {
							UserID    int64   `json:"userId"`
							Name      string  `json:"name"`
							FirstName *string `json:"firstName"`
							LastName  *string `json:"lastName"`
							Avatar    struct {
								Images struct {
									Small string `json:"small"`
									Big   string `json:"big"`
								} `json:"images"`
							} `json:"avatar"`
						} `json:"user"`
						Direction string `json:"direction"`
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
							} `json:"files"`
						} `json:"content"`
						CreatedAt string `json:"createdAt"`
					}{
						MessageID: "m1",
						User: struct {
							UserID    int64   `json:"userId"`
							Name      string  `json:"name"`
							FirstName *string `json:"firstName"`
							LastName  *string `json:"lastName"`
							Avatar    struct {
								Images struct {
									Small string `json:"small"`
									Big   string `json:"big"`
								} `json:"images"`
							} `json:"avatar"`
						}{UserID: 4, Name: "n"},
						Direction: "in",
						Content: struct {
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
							} `json:"files"`
						}{Text: "hello"},
						CreatedAt: "2020-01-01",
					},
				},
			},
		})

		case "/v1/get-messages":
			writeBaseResponse(w, http.StatusOK, MessagesResponse{ChatID: 123, TotalCount: 1})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c := newTestClient(ts)

	t.Run("GetChats", func(t *testing.T) {
		res, err := c.GetChats(context.Background(), "t", "", "", 1, 10, 0, "", "")
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if res.TotalCount != 1 || len(res.Chats) != 1 || res.Chats[0].ChatID != 123 {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("GetChatMessages", func(t *testing.T) {
		res, err := c.GetChatMessages(context.Background(), "t", 123, 1, 20, false)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if res.ChatID != 123 {
			t.Fatalf("unexpected chat id: %d", res.ChatID)
		}
	})
}

func TestCalltracking_GetCallsByPeriod(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/get-calls-report" {
			writeBaseResponse(w, http.StatusOK, CallsResponse{Calls: []struct {
				SourcePhone       string `json:"sourcePhone"`
				CalltrackingPhone string `json:"calltrackingPhone"`
				DestinationPhone  string `json:"destinationPhone"`
				Duration          int64  `json:"duration"`
				Status            string `json:"status"`
				CallID            int64  `json:"callId"`
				EmployeeID        int64  `json:"employeeId"`
				Date              string `json:"date"`
				DateTime          string `json:"datetime"`
				Offer             struct {
					ID         int64   `json:"id"`
					ExternalID *string `json:"externalId"`
					URL        *string `json:"url"`
				} `json:"offer"`
			}{
				{SourcePhone: "s", CalltrackingPhone: "ct", DestinationPhone: "d", Duration: 10, Status: "success", CallID: 1, EmployeeID: 2, Date: "2020-01-01", DateTime: "2020-01-01T00:00:00Z"},
			}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	res, err := c.GetCallsByPeriod(context.Background(), "t", "2020-01-01", "2020-01-02", 1, 10, 0)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(res.Calls) != 1 || res.Calls[0].CallID != 1 {
		t.Fatalf("unexpected calls: %+v", res)
	}
}

func TestAds_GetAdsAndInfoAndStats(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/get-my-offers":
			writeBaseResponse(w, http.StatusOK, AdsResponse{TotalCount: 1, Announcements: []struct {
				ID           int64  `json:"id"`
				UserID       int64  `json:"userId"`
				Source       string `json:"source"`
				Status       string `json:"status"`
				CreationDate string `json:"creationDate"`
			}{
				{ID: 1, UserID: 2, Source: "src", Status: "active", CreationDate: "2020-01-01"},
			}})
		case "/v1/get-my-offers-detail":
			writeBaseResponse(w, http.StatusOK, AdsInfoResponse{Offers: []struct {
				URL       string `json:"url"`
				Title     string `json:"title"`
				Price     string `json:"price"`
				Address   string `json:"address"`
				MainPhoto struct {
					URL     string `json:"url"`
					MiniURL string `json:"miniUrl"`
				} `json:"mainPhoto"`
				ExternalID      string `json:"externalId"`
				PublishedUserID int64  `json:"publishedUserId"`
				ID              int64  `json:"id"`
			}{
				{URL: "u", Title: "t", Price: "1 ₽", Address: "a", ExternalID: "ext", PublishedUserID: 2, ID: 1},
			}})
		case "/v1/get-views-statistics-by-days":
			writeBaseResponse(w, http.StatusOK, AdsInfoResponse{Offers: []struct {
				URL       string `json:"url"`
				Title     string `json:"title"`
				Price     string `json:"price"`
				Address   string `json:"address"`
				MainPhoto struct {
					URL     string `json:"url"`
					MiniURL string `json:"miniUrl"`
				} `json:"mainPhoto"`
				ExternalID      string `json:"externalId"`
				PublishedUserID int64  `json:"publishedUserId"`
				ID              int64  `json:"id"`
			}{
				{URL: "u2", Title: "t2", Price: "2 ₽", Address: "a2", ExternalID: "ext2", PublishedUserID: 3, ID: 2},
			}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c := newTestClient(ts)

	if res, err := c.GetAds(context.Background(), "t", 1, 10, "", nil, nil); err != nil {
		t.Fatalf("GetAds err: %v", err)
	} else if res.TotalCount != 1 {
		t.Fatalf("unexpected GetAds: %+v", res)
	}

	if res, err := c.GetAdsInfo(context.Background(), "t", []int64{1}); err != nil {
		t.Fatalf("GetAdsInfo err: %v", err)
	} else if len(res.Offers) != 1 || res.Offers[0].ID != 1 {
		t.Fatalf("unexpected GetAdsInfo: %+v", res)
	}

	if res, err := c.GetAdStats(context.Background(), "t", []int64{2}, "2020-01-01", "2020-01-02"); err != nil {
		t.Fatalf("GetAdStats err: %v", err)
	} else if len(res.Offers) != 1 || res.Offers[0].ID != 2 {
		t.Fatalf("unexpected GetAdStats: %+v", res)
	}
}

func TestAds_ErrorMapping(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/get-my-offers" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	if _, err := c.GetAds(context.Background(), "t", 1, 10, "", nil, nil); err != ErrBadRequest {
		t.Fatalf("expected ErrBadRequest, got: %v", err)
	}
}
