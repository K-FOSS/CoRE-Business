package main

import (
	"encoding/json"
	"net/http"
	"os"
	"sort"
	"strings"
)

func (s *server) groups(r *http.Request) []string {
	var groups []string
	// Authentik's standard header is authoritative, including an empty value.
	// Never merge a client-supplied custom header over the verified group set.
	if _, present := r.Header[http.CanonicalHeaderKey("X-Authentik-Groups")]; present {
		groups = strings.Split(r.Header.Get("X-Authentik-Groups"), "|")
	} else {
		if json.Unmarshal([]byte(r.Header.Get("X-Auth-Groups")), &groups) != nil {
			groups = nil
		}
	}
	seen := map[string]bool{}
	result := []string{}
	for _, group := range groups {
		if group != "" && !seen[group] {
			seen[group] = true
			result = append(result, group)
		}
	}
	return result
}
func (s *server) isAdmin(r *http.Request) bool {
	if r.Header.Get("X-Authentik-Username") == "" {
		return false
	}
	name := os.Getenv("SMS_ADMIN_GROUP")
	if name == "" {
		name = "AVoIP Admins"
	}
	for _, group := range s.groups(r) {
		if group == name {
			return true
		}
	}
	return false
}
func (s *server) requireAdmin(w http.ResponseWriter, r *http.Request, mutation bool) bool {
	if !s.isAdmin(r) || (mutation && !sameOrigin(r)) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	return true
}
func numberVariants(numbers []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, value := range numbers {
		if number, ok := normalizePhoneNumber(value); ok {
			for _, v := range []string{number, strings.TrimPrefix(number, "+")} {
				if !seen[v] {
					seen[v] = true
					result = append(result, v)
				}
			}
		}
	}
	return result
}
func (s *server) visibleNumbers(r *http.Request) ([]string, error) {
	if r.Header.Get("X-Authentik-Username") == "" {
		return nil, nil
	}
	if !s.isAdmin(r) {
		return s.allowedNumbers(r), nil
	}
	values := s.allowedNumbers(r)
	var stored []struct{ Number string }
	if err := s.readORM.WithContext(r.Context()).Model(&smsRecord{}).Select("DISTINCT CASE WHEN direction = 'outbound' THEN sender ELSE recipient END AS number").Scan(&stored).Error; err != nil {
		return nil, err
	}
	for _, row := range stored {
		values = append(values, row.Number)
	}
	providers, err := s.providers(r.Context())
	if err != nil {
		return nil, err
	}
	for _, p := range providers {
		values = append(values, p.Numbers...)
	}
	return numberVariants(values), nil
}
func (s *server) deleteMessage(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r, true) {
		return
	}
	id := r.PathValue("id")
	if id == "" || len(id) > 200 {
		http.Error(w, "invalid message", 400)
		return
	}
	if err := s.deleteStoredMessage(r.Context(), id, r.Header.Get("X-Authentik-Username")); err != nil {
		http.Error(w, "delete failed", 503)
		return
	}
	s.logger.Info("SMS message deleted", "message_id", id, "actor", r.Header.Get("X-Authentik-Username"))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
func sortedCanonical(values []string) []string {
	result := []string{}
	for _, v := range numberVariants(values) {
		if strings.HasPrefix(v, "+") {
			result = append(result, v)
		}
	}
	sort.Strings(result)
	return result
}

func (s *server) adminURL(r *http.Request) string {
	if s.isAdmin(r) {
		return os.Getenv("AVOIP_ADMIN_URL")
	}
	return ""
}
