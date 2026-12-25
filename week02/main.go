package main

import (
	"catalog/catalog"
	"errors"
	"fmt"
)

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{
		ID:     id,
		Title:  "Test Book",
		Author: "Nobody",
		Year:   2000,
	}, nil
}

func show(f catalog.Finder, id int) {
	book, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", book)
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 0, Title: "War", Author: "Tolstoy", Year: 2000},
		{ID: 1, Title: "Nano", Author: "Machine", Year: 2001},
		{ID: 1, Title: "Nano", Author: "Machine", Year: 2001},
	}

	for _, book := range books {
		if err := c.Add(book); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("Books in catalog:", c.Len())

	for _, book := range c.All() {
		fmt.Println(book)
	}

	show(c, 1)
	show(c, 10)

	_, err := c.FindByID(10)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 10)

	runBasic()
	runIntermediate()
	runAdvanced()
}
