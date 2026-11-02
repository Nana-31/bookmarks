package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

func NewStatusNotFound(msg string) *APIError {
	return &APIError{StatusCode: http.StatusNotFound, Message: msg}
}

func (s *Storage) getDatas(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")

	if name == "" {
		return &APIError{StatusCode: http.StatusBadRequest, Message: "имя не может быть пустым"}
	}

	s.Mu.RLock()
	defer s.Mu.RUnlock()

	current, ok := s.M[name]
	if !ok {
		return NewStatusNotFound("такого элемента не существует, либо название введено неверно")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(current)
}

func NewStatusBadRequest(msg string) *APIError {
	return &APIError{StatusCode: http.StatusBadRequest, Message: msg}
}

func validateDatas(el *Bookmark) error {
	if el.Name == "" {
		return NewStatusBadRequest("имя не может быть пустым")
	}

	if el.Url == "" {
		return NewStatusBadRequest("ссылка не может быть пустой")
	}

	if el.Utility < 0 || el.Utility > 10 {
		return NewStatusBadRequest("оценка должна быть в пределах от 0 до 10 включительно")
	}

	return nil
}

func (s *Storage) postDatas(w http.ResponseWriter, r *http.Request) error {
	var current Bookmark

	if err := json.NewDecoder(r.Body).Decode(&current); err != nil {
		return NewStatusBadRequest("некорректные данные в json-запросе")
	}

	if err := validateDatas(&current); err != nil {
		return err
	}

	s.Mu.Lock()
	if _, ok := s.M[current.Name]; ok {
		s.Mu.Unlock()
		return &APIError{StatusCode: http.StatusConflict, Message: "такое название уже существует"}
	}

	s.currentID++
	current.ID = s.currentID
	s.M[current.Name] = current
	s.Mu.Unlock()

	response := struct {
		Name string `json:"name"`
	}{Name: current.Name}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(response)
}

func (s *Storage) putDatas(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")
	if name == "" {
		return NewStatusBadRequest("название не может быть пустым")
	}

	var current Bookmark
	err := json.NewDecoder(r.Body).Decode(&current)
	if err != nil {
		return NewStatusBadRequest("некорректный json-запросе")
	}

	if err := validateDatas(&current); err != nil {
		return err
	}

	s.Mu.Lock()

	now, ok := s.M[name]
	if !ok {
		s.Mu.Unlock()
		return NewStatusNotFound("такого элемента не существует")
	}

	if current.Name != name {
		if _, ok := s.M[current.Name]; ok {
			s.Mu.Unlock()
			return &APIError{StatusCode: http.StatusConflict, Message: "элемент с таким именем уже существует"}
		}
		delete(s.M, name)
	}

	now.Name = current.Name
	now.Url = current.Url
	now.Utility = current.Utility

	s.M[current.Name] = now
	s.Mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(now)
}

func (s *Storage) delData(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")
	if name == "" {
		return NewStatusBadRequest("название не может быть пустым")
	}

	s.Mu.Lock()
	defer s.Mu.Unlock()

	if _, ok := s.M[name]; !ok {
		return NewStatusNotFound("такого элемента не существует")
	}

	delete(s.M, name)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Storage) list(w http.ResponseWriter, r *http.Request) error {
	limit := r.URL.Query().Get("limit")
	lim, err := strconv.Atoi(limit)
	count := 0
	if err != nil || lim <= 0 {
		lim = 10
	}
	if lim > 100 {
		lim = 100
	}

	res := make([]Bookmark, 0, lim)

	s.Mu.RLock()
	defer s.Mu.RUnlock()

	for _, elem := range s.M {
		if count >= lim {
			break
		}
		res = append(res, elem)
		count++
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(res)
}

func main() {
	st := Storage{
		M: make(map[string]Bookmark),
	}
	http.HandleFunc("GET /bookmarks/{name}", middlewar(st.getDatas))
	http.HandleFunc("POST /bookmarks", middlewar(st.postDatas))
	http.HandleFunc("PUT /bookmarks/{name}", middlewar(st.putDatas))
	http.HandleFunc("DELETE /bookmarks/{name}", middlewar(st.delData))
	http.HandleFunc("GET /bookmarks", middlewar(st.list))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
