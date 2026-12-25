package main

import (
	"catalog/catalog"
	"fmt"
)

type Member struct {
	ID    int
	Name  string
	Email string
}

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, book := range books {
		result[book.Author] = append(result[book.Author], book)
	}

	return result
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

type SliceCatalog struct {
	books []catalog.Book
}

func (c *SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, book := range c.books {
		if book.ID == id {
			return book, nil
		}
	}

	return catalog.Book{}, catalog.ErrNotFound
}

func runBasic() {
	fmt.Println("\nBasic")

	fmt.Println("B1")

	m1 := Member{
		ID:    1,
		Name:  "Alex",
		Email: "alex@example.com",
	}

	var m2 Member
	m2.ID = 2
	m2.Name = "John"
	m2.Email = "john@example.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	fmt.Println("B2")
	fmt.Println("Prediction: 2 3 3 3 4 6")

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	fmt.Println("B3")

	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]

		if !ok {
			fmt.Println(name, "no such student")
		} else if score == 0 {
			fmt.Println(name, "score 0 (present)")
		} else {
			fmt.Println(name, "score", score)
		}
	}

	fmt.Println("B4")

	books := []catalog.Book{
		{ID: 1, Title: "Go", Year: 2022},
		{ID: 2, Title: "Java", Year: 2022},
		{ID: 3, Title: "Python", Year: 2024},
	}

	counts := make(map[int]int)

	for _, book := range books {
		counts[book.Year]++
	}

	fmt.Println("Books from 2022:", counts[2022])
}

func runIntermediate() {
	fmt.Println("\nIntermediate")

	fmt.Println("I1")

	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))

	fmt.Println("I2")

	books := []catalog.Book{
		{ID: 1, Title: "War and Peace", Author: "Tolstoy"},
		{ID: 2, Title: "Anna Karenina", Author: "Tolstoy"},
		{ID: 3, Title: "Go", Author: "Alex"},
	}

	grouped := byAuthor(books)

	for _, book := range grouped["Tolstoy"] {
		fmt.Println(book.Title)
	}

	fmt.Println("I3")
	fmt.Println("Prediction: [1 2 99 4]")

	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)

	fmt.Println(nums)

	fmt.Println("I4")
	show(emptyFinder{}, 42)
}

func runAdvanced() {
	fmt.Println("\nAdvanced")

	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "Go Basics"},
		{ID: 2, Title: "Java Basics"},
		{ID: 3, Title: "Advanced Go"},
	}

	for _, book := range books {
		if err := c.Add(book); err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println("A1")

	if err := c.Rename(1, "Learning Go"); err != nil {
		fmt.Println(err)
	}

	show(c, 1)

	fmt.Println("A2")

	for _, book := range c.Search("GO") {
		fmt.Println(book)
	}

	fmt.Println("A3")

	if err := c.Remove(2); err != nil {
		fmt.Println(err)
	}

	show(c, 3)
	show(c, 2)

	fmt.Println("A4")

	sc := &SliceCatalog{books: c.All()}

	show(sc, 3)

	fmt.Println("Catalog uses a map for average O(1) lookup.")
	fmt.Println("SliceCatalog uses a linear O(n) search.")
}
