package models

import "time"

type Status string
const (
	StatusAFazer     Status = "a_fazer"
	StatusEmProgresso Status = "em_progresso"
	StatusConcluida   Status = "concluida"
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}