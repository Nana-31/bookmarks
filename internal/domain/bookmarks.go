package domain

// "encoding/json"
// "errors"
// "fmt"
// "log"
// "net/http"
// "sync"
// "time"

type Bookmark struct {
	ID          int    `json:"id"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Utility     int    `json:"utility"`
	Description string `json:"description"`
	Url         string `json:"url"`
}
