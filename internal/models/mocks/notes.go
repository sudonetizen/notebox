package mocks 

import (
	"time"
	
	"notebox/internal/models"
)


type NoteModel struct{} 


var mockNote = models.Note{
	ID: 1, 
	Title: "mock title",
	Content: "mock content",
	Created: time.Now(),
	Expires: time.Now(),
} 


func (m *NoteModel) Insert(title, content string, expires int) (int, error) {
	return 2, nil 
}


func (m *NoteModel) Get(id int) (models.Note, error) {
	switch id {
	case 1:
		return mockNote, nil 
	default:
		return models.Note{}, models.ErrNoRecord 
	}
}


func (m *NoteModel) Latest() ([]models.Note, error) {
	return []models.Note{mockNote}, nil 
}
