// estructura de los datos

package models

import "time"

type Post struct {
	ID      int    `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	Is_published bool `json:"is_published"`
	Created_at time.Time `json:"created_at"`
	User_id *int `json:"user_id"`
}
