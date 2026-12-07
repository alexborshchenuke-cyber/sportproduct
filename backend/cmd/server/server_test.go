package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := NewStore(db)
	admin, err := newAdminAPI(store, "admin@volt.ru", "secret123")
	if err != nil {
		t.Fatal(err)
	}
	handler := &api{store: store}
	server := httptest.NewServer(buildMux(handler, admin, t.TempDir()))
	t.Cleanup(func() {
		server.Close()
		db.Close()
	})
	return server
}

func getJSON(t *testing.T, url string, target any) int {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if target != nil {
		if err := json.NewDecoder(response.Body).Decode(target); err != nil {
			t.Fatal(err)
		}
	}
	return response.StatusCode
}

func postJSON(t *testing.T, url string, payload any) *http.Response {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func TestProductsSeedFiltersAndPagination(t *testing.T) {
	server := newTestServer(t)

	var catalog struct {
		Items []Product `json:"items"`
		Total int       `json:"total"`
	}
	if status := getJSON(t, server.URL+"/api/products?limit=100", &catalog); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if catalog.Total != 10 || len(catalog.Items) != 10 {
		t.Fatalf("seed: total = %d, items = %d", catalog.Total, len(catalog.Items))
	}

	checks := map[string]int{
		"/api/products?q=часы":                        1,
		"/api/products?category=shoes":                3,
		"/api/products?discount=1":                    2,
		"/api/products?new=1":                         2,
		"/api/products?maxPrice=5000":                 3,
		"/api/products?category=outdoor":              2,
		"/api/products?q=отсутствует":                 0,
		"/api/products?category=gadgets":              1,
		"/api/products?minPrice=10000&maxPrice=15000": 3,
	}
	for query, expected := range checks {
		catalog = struct {
			Items []Product `json:"items"`
			Total int       `json:"total"`
		}{}
		getJSON(t, server.URL+query, &catalog)
		if catalog.Total != expected {
			t.Errorf("%s: total = %d, ожидалось %d", query, catalog.Total, expected)
		}
	}

	getJSON(t, server.URL+"/api/products?limit=2&page=3", &catalog)
	if len(catalog.Items) != 2 || catalog.Total != 10 {
		t.Errorf("pagination: items = %d, total = %d", len(catalog.Items), catalog.Total)
	}
}

func TestOrderValidationAndCreation(t *testing.T) {
	server := newTestServer(t)

	response := postJSON(t, server.URL+"/api/orders", OrderRequest{Name: "Иван", Email: "ivan@example.ru", Phone: "+79165551353", Delivery: "pickup", Items: []OrderItem{}})
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("пустая корзина: status = %d", response.StatusCode)
	}
	response.Body.Close()

	response = postJSON(t, server.URL+"/api/orders", OrderRequest{
		Name: "Иван", Surname: "Петров", Email: "ivan@example.ru", Phone: "+79165551353",
		Delivery: "courier", Address: "Тверская, 12", Payment: "receipt", PromoCode: "START15",
		Items: []OrderItem{{ID: "volt-flux", Qty: 1, Option: "42"}},
	})
	var created struct {
		Order Order `json:"order"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("заказ: status = %d", response.StatusCode)
	}
	if created.Order.Subtotal != 12990 || created.Order.Discount != 1948 || created.Order.Total != 11042 {
		t.Fatalf("расчёт заказа неверен: %+v", created.Order)
	}

	response = postJSON(t, server.URL+"/api/orders", OrderRequest{
		Name: "Иван", Email: "ivan@example.ru", Phone: "+79165551353", Delivery: "pickup", Payment: "online",
		Items: []OrderItem{{ID: "flow-mat", Qty: 2}},
	})
	var online struct {
		Order Order `json:"order"`
	}
	if err := json.NewDecoder(response.Body).Decode(&online); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated || online.Order.Total != 6580 {
		t.Fatalf("online order: status = %d, order = %+v", response.StatusCode, online)
	}

	response = postJSON(t, server.URL+"/api/newsletter", NewsletterRequest{Email: "bad"})
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("newsletter: status = %d", response.StatusCode)
	}
	response.Body.Close()
}

func TestAdminAuthAndProductCRUD(t *testing.T) {
	server := newTestServer(t)

	response, err := http.Get(server.URL + "/api/admin/orders")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("orders без авторизации: status = %d", response.StatusCode)
	}

	response = postJSON(t, server.URL+"/api/admin/login", map[string]string{"email": "admin@volt.ru", "password": "wrong"})
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("неверный пароль: status = %d", response.StatusCode)
	}

	response = postJSON(t, server.URL+"/api/admin/login", map[string]string{"email": "admin@volt.ru", "password": "secret123"})
	cookies := response.Cookies()
	response.Body.Close()
	if response.StatusCode != http.StatusOK || len(cookies) == 0 {
		t.Fatalf("login: status = %d, cookies = %d", response.StatusCode, len(cookies))
	}
	client := &http.Client{Jar: cookieJar(cookies)}

	newProduct := Product{ID: "test-product", Name: "VOLT Test", Category: "Тренировки / Тест", Price: 1000, Image: "assets/images/yoga.jpg", Description: "Тестовый товар"}
	body, _ := json.Marshal(newProduct)
	request, _ := http.NewRequest(http.MethodPost, server.URL+"/api/admin/products", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create product: status = %d", response.StatusCode)
	}

	if status := getJSON(t, server.URL+"/api/products/test-product", &Product{}); status != http.StatusOK {
		t.Fatalf("get created product: status = %d", status)
	}

	request, _ = http.NewRequest(http.MethodDelete, server.URL+"/api/admin/products/test-product", nil)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("delete product: status = %d", response.StatusCode)
	}
	if status := getJSON(t, server.URL+"/api/products/test-product", nil); status != http.StatusNotFound {
		t.Fatalf("deleted product: status = %d", status)
	}
}

func cookieJar(cookies []*http.Cookie) *cookieJarStub {
	return &cookieJarStub{cookies: cookies}
}

type cookieJarStub struct {
	cookies []*http.Cookie
}

func (j *cookieJarStub) SetCookies(_ *url.URL, _ []*http.Cookie) {}
func (j *cookieJarStub) Cookies(_ *url.URL) []*http.Cookie       { return j.cookies }
