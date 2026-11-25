// Package holdedapi baja de la API v2 de Holded el PDF de las facturas y abonos emitidos, lo único que Kuestor toma de
// Holded (ADR 0010). Solo lee de Holded; nunca escribe en Holded.
package holdedapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	Base      = "https://api.holded.com/api/v2"
	keyFile   = ".config/archivo-fiscal/holded-api-key"
	pageSize  = "100"
	maxPages  = 200
	bodyLimit = 32 << 20
)

type Cliente struct {
	Base  string
	HTTP  *http.Client
	Clave string
}

// Clave lee la clave de HOLDED_API_KEY o de ~/.config/archivo-fiscal/holded-api-key; vacía si no hay ninguna.
func Clave() (string, error) {
	if key := strings.TrimSpace(os.Getenv("HOLDED_API_KEY")); key != "" {
		return key, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(home, keyFile))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func Nuevo(key string) Cliente {
	return Cliente{Base: Base, HTTP: &http.Client{Timeout: 60 * time.Second}, Clave: key}
}

type page struct {
	Items   []json.RawMessage `json:"items"`
	Cursor  *string           `json:"cursor"`
	HasMore bool              `json:"has_more"`
}

func (c Cliente) list(path string, query url.Values) ([]json.RawMessage, error) {
	var items []json.RawMessage
	cursor := ""
	for n := 0; n < maxPages; n++ {
		values := url.Values{}
		for key, value := range query {
			values[key] = value
		}
		values.Set("limit", pageSize)
		if cursor != "" {
			values.Set("cursor", cursor)
		}
		request, err := http.NewRequest(http.MethodGet, c.Base+"/"+path+"?"+values.Encode(), nil)
		if err != nil {
			return nil, err
		}
		request.Header.Set("Authorization", "Bearer "+c.Clave)
		request.Header.Set("Accept", "application/json")
		response, err := c.HTTP.Do(request)
		if err != nil {
			return nil, fmt.Errorf("holded %s: %w", path, err)
		}
		body, err := io.ReadAll(io.LimitReader(response.Body, bodyLimit))
		response.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("holded %s: %w", path, err)
		}
		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("holded %s: HTTP %d (comprobar la clave de la API y sus permisos)", path, response.StatusCode)
		}
		var result page
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("holded %s: respuesta no esperada: %w", path, err)
		}
		items = append(items, result.Items...)
		if !result.HasMore || result.Cursor == nil || *result.Cursor == "" {
			return sortByID(items)
		}
		cursor = *result.Cursor
	}
	return nil, fmt.Errorf("holded %s: demasiadas páginas", path)
}

func sortByID(items []json.RawMessage) ([]json.RawMessage, error) {
	type keyed struct {
		id   string
		item json.RawMessage
	}
	var all []keyed
	for _, item := range items {
		var probe struct {
			ID any `json:"id"`
		}
		if err := json.Unmarshal(item, &probe); err != nil {
			return nil, err
		}
		all = append(all, keyed{fmt.Sprint(probe.ID), item})
	}
	slices.SortStableFunc(all, func(a, b keyed) int { return strings.Compare(a.id, b.id) })
	var sorted []json.RawMessage
	for _, item := range all {
		sorted = append(sorted, item.item)
	}
	return sorted, nil
}

func encode(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func readFile(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func decodeAll[T any](items []json.RawMessage) ([]T, error) {
	result := make([]T, 0, len(items))
	for _, item := range items {
		var value T
		if err := json.Unmarshal(item, &value); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}
