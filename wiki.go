package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type Page struct {
	Title string
	Body  []byte
}

// This is a method named save that takes as its receiver p, a pointer to Page .
// It takes no parameters, and returns a value of type error.
func (p *Page) save() error {
	os.MkdirAll("data", 0755)
	filename := filepath.Join("data", p.Title+".txt")
	return os.WriteFile(filename, p.Body, 0600)
}

// This is a function named loadPage that takes as its parameter title, a string, and returns a pointer to a Page and an error.
// If the file does not exist, it returns nil and an error.
func loadPage(title string) (*Page, error) {
	filename := filepath.Join("data", title+".txt")
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

// wikiMain is kept for learning/demo purposes, but it is not the package entrypoint.
func wikiMain() {
	p1 := &Page{Title: "TestPage", Body: []byte("This is a sample Page.")}
	p1.save()
	p2, _ := loadPage("TestPage")
	fmt.Println(string(p2.Body))
}
