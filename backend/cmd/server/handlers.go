package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

type api struct {
	store *Store
}

type OrderItem struct {
	ID     string `json:"id"`
	Qty    int    `json:"qty"`
	Option string `json:"option"`
}

type OrderRequest struct {
	Name        string      `json:"name"`
	Surname     string      `json:"surname"`
	Email       string      `json:"email"`
	Phone       string      `json:"phone"`
	Delivery    string      `json:"delivery"`
	City        string      `json:"city"`
	Address     string      `json:"address"`
	Date        string      `json:"date"`
	PickupStore string      `json:"pickupStore"`
	Payment     string      `json:"payment"`
	Comment     string      `json:"comment"`
	PromoCode   string      `json:"promoCode"`
	Items       []OrderItem `json:"items"`
}

type QuickOrderRequest struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Date      string `json:"date"`
	Comment   string `json:"comment"`
}

type FeedbackRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Topic   string `json:"topic"`
	Message string `json:"message"`
}

type NewsletterRequest struct {
	Email string `json:"email"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		return errors.New("некорректный JSON")
	}
	return nil
}

func validEmail(value string) bool {
	return emailPattern.MatchString(strings.TrimSpace(value))
}

func validPhone(value string) bool {
	digits := 0
	for _, char := range value {
		if char >= '0' && char <= '9' {
			digits++
		}
	}
	return digits >= 10 && digits <= 15
}

func validName(value string) bool {
	length := utf8.RuneCountInString(strings.TrimSpace(value))
	return length >= 2 && length <= 100
}

func queryInt(r *http.Request, key string) int {
	value, _ := strconv.Atoi(r.URL.Query().Get(key))
	return value
}

func (a *api) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *api) listProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := ProductFilter{
		Query:        strings.TrimSpace(query.Get("q")),
		MaxPrice:     queryInt(r, "maxPrice"),
		MinPrice:     queryInt(r, "minPrice"),
		DiscountOnly: query.Get("discount") == "1" || query.Get("discount") == "true",
		NewOnly:      query.Get("new") == "1" || query.Get("new") == "true",
		Sort:         query.Get("sort"),
		Page:         queryInt(r, "page"),
		Limit:        queryInt(r, "limit"),
	}
	if category := query.Get("category"); category != "" {
		for _, item := range strings.Split(category, ",") {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				filter.Categories = append(filter.Categories, trimmed)
			}
		}
	}
	items, total, err := a.store.ListProducts(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить каталог")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": filter.Page, "limit": filter.Limit})
}

func (a *api) getProduct(w http.ResponseWriter, r *http.Request) {
	product, err := a.store.GetProduct(r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "товар не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить товар")
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (a *api) createOrder(w http.ResponseWriter, r *http.Request) {
	var request OrderRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validName(request.Name) || !validEmail(request.Email) || !validPhone(request.Phone) {
		writeError(w, http.StatusBadRequest, "проверьте имя, e-mail и телефон")
		return
	}
	if request.Delivery != "courier" && request.Delivery != "pickup" {
		writeError(w, http.StatusBadRequest, "выберите способ получения")
		return
	}
	if request.Delivery == "courier" && strings.TrimSpace(request.Address) == "" {
		writeError(w, http.StatusBadRequest, "укажите адрес доставки")
		return
	}
	if len(request.Items) == 0 {
		writeError(w, http.StatusBadRequest, "корзина пуста")
		return
	}

	subtotal := 0
	for _, item := range request.Items {
		product, err := a.store.GetProduct(item.ID)
		if err != nil || item.Qty < 1 || item.Qty > 99 {
			writeError(w, http.StatusBadRequest, "некорректный состав заказа")
			return
		}
		subtotal += product.Price * item.Qty
	}
	discount := 0
	if strings.EqualFold(strings.TrimSpace(request.PromoCode), "START15") {
		discount = subtotal * 15 / 100
	}
	deliveryFee := 0
	if request.Delivery == "courier" && subtotal < 10000 {
		deliveryFee = 590
	}
	total := subtotal - discount + deliveryFee

	order, err := a.store.CreateOrder(request, subtotal, discount, deliveryFee, total)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить заказ")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"order": order})
}

func (a *api) createQuickOrder(w http.ResponseWriter, r *http.Request) {
	var request QuickOrderRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := a.store.GetProduct(request.ProductID); err != nil {
		writeError(w, http.StatusBadRequest, "товар не найден")
		return
	}
	if !validName(request.Name) || !validPhone(request.Phone) {
		writeError(w, http.StatusBadRequest, "проверьте имя и телефон")
		return
	}
	if err := a.store.CreateQuickOrder(request); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить заявку")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func (a *api) createFeedback(w http.ResponseWriter, r *http.Request) {
	var request FeedbackRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validName(request.Name) || !validEmail(request.Email) {
		writeError(w, http.StatusBadRequest, "проверьте имя и e-mail")
		return
	}
	if utf8.RuneCountInString(strings.TrimSpace(request.Message)) < 10 {
		writeError(w, http.StatusBadRequest, "сообщение должно содержать не менее 10 символов")
		return
	}
	if err := a.store.CreateFeedback(request); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить сообщение")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func (a *api) subscribe(w http.ResponseWriter, r *http.Request) {
	var request NewsletterRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validEmail(request.Email) {
		writeError(w, http.StatusBadRequest, "введите корректный e-mail")
		return
	}
	if err := a.store.Subscribe(strings.TrimSpace(request.Email)); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось сохранить подписку")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok", "promoCode": "START15"})
}
