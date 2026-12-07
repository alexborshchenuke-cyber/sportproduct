package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const adminCookie = "volt_admin"

var productIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,60}$`)

type adminAPI struct {
	store        *Store
	email        string
	passwordHash []byte
}

func newAdminAPI(store *Store, email, password string) (*adminAPI, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &adminAPI{store: store, email: email, passwordHash: hash}, nil
}

func randomToken(size int) string {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buffer)
}

func (a *adminAPI) login(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	emailOK := strings.EqualFold(strings.TrimSpace(request.Email), a.email)
	passwordOK := bcrypt.CompareHashAndPassword(a.passwordHash, []byte(request.Password)) == nil
	if !emailOK || !passwordOK {
		writeError(w, http.StatusUnauthorized, "неверный e-mail или пароль")
		return
	}
	token := randomToken(32)
	if err := a.store.CreateSession(token, time.Now().Add(24*time.Hour)); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать сессию")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: adminCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 86400})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *adminAPI) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(adminCookie); err == nil {
		a.store.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: adminCookie, Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *adminAPI) session(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "email": a.email})
}

func (a *adminAPI) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(adminCookie)
		if err != nil || !a.store.SessionValid(cookie.Value) {
			writeError(w, http.StatusUnauthorized, "требуется вход в админ-панель")
			return
		}
		next(w, r)
	}
}

func validateProduct(product Product) error {
	switch {
	case !productIDPattern.MatchString(product.ID):
		return errors.New("id: строчные латинские буквы, цифры и дефис")
	case !validName(product.Name):
		return errors.New("укажите название")
	case strings.TrimSpace(product.Category) == "":
		return errors.New("укажите категорию")
	case product.Price <= 0:
		return errors.New("цена должна быть больше нуля")
	case product.OldPrice != nil && *product.OldPrice <= product.Price:
		return errors.New("старая цена должна быть выше текущей")
	case strings.TrimSpace(product.Image) == "":
		return errors.New("укажите путь к изображению")
	case strings.TrimSpace(product.Description) == "":
		return errors.New("укажите описание")
	}
	if product.Options == nil {
		product.Options = []string{}
	}
	if product.Specs == nil {
		product.Specs = map[string]string{}
	}
	return nil
}

func (a *adminAPI) createProduct(w http.ResponseWriter, r *http.Request) {
	var product Product
	if err := decodeJSON(w, r, &product); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	product.ID = strings.TrimSpace(product.ID)
	if err := validateProduct(product); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := a.store.GetProduct(product.ID); err == nil {
		writeError(w, http.StatusConflict, "товар с таким id уже существует")
		return
	}
	if err := a.store.CreateProduct(product); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать товар")
		return
	}
	writeJSON(w, http.StatusCreated, product)
}

func (a *adminAPI) updateProduct(w http.ResponseWriter, r *http.Request) {
	var product Product
	if err := decodeJSON(w, r, &product); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	product.ID = r.PathValue("id")
	if err := validateProduct(product); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	err := a.store.UpdateProduct(product.ID, product)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "товар не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось обновить товар")
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (a *adminAPI) deleteProduct(w http.ResponseWriter, r *http.Request) {
	err := a.store.DeleteProduct(r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "товар не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось удалить товар")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *adminAPI) orders(w http.ResponseWriter, _ *http.Request) {
	items, err := a.store.ListOrders()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить заказы")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *adminAPI) updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	allowed := map[string]bool{"new": true, "confirmed": true, "shipped": true, "done": true, "cancelled": true}
	if !allowed[request.Status] {
		writeError(w, http.StatusBadRequest, "неизвестный статус")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный id")
		return
	}
	err = a.store.UpdateOrderStatus(id, request.Status)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "заказ не найден")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось обновить статус")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *adminAPI) quickOrders(w http.ResponseWriter, _ *http.Request) {
	items, err := a.store.ListQuickOrders()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить заявки")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *adminAPI) feedback(w http.ResponseWriter, _ *http.Request) {
	items, err := a.store.ListFeedback()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить сообщения")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *adminAPI) subscribers(w http.ResponseWriter, _ *http.Request) {
	items, err := a.store.ListSubscribers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось получить подписчиков")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
