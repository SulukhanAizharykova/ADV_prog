package main

import (
	"errors"
	"fmt"
	"sort"

	"github.com/SulukhanAizharykova/ap1-assignment1/task2/catalog"
)

func printBooks(books []catalog.Book) {
	for _, b := range books {
		status := "available"
		if !b.Available {
			status = "borrowed"
		}
		fmt.Printf("  #%d %-24s %-10s %d %s %v\n", b.ID, b.Title, b.Author, b.Year, status, b.Tags)
	}
}

func main() {
	var store catalog.Store = catalog.NewMemoryStore()

	tags := []string{"go", "beginner"}
	books := []catalog.Book{
		{Title: "The Gopher's Handbook", Author: "A. Gopher", Year: 2026, Tags: tags},
		{Title: "Web Apps with Gin", Author: "D. Coder", Year: 2024, Tags: []string{"go", "web"}},
		{Title: "", Author: "Nobody", Year: 2020},
		{Title: "Concurrency in Practice", Author: "A. Gopher", Year: 2019, Tags: []string{"go", "concurrency"}},
		{Title: "SQL for Everyone", Author: "B. Data", Year: 2021, Tags: []string{"databases"}},
	}
	for _, b := range books {
		id, err := store.Add(b)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("added", id, b.Title)
	}

	// The store copied the tags, so book 1 keeps [go beginner].
	tags[0] = "CHANGED"

	fmt.Println("list:")
	printBooks(store.List())

	fmt.Printf("search %q:\n", "gopher")
	printBooks(catalog.Search(store, "gopher"))

	index := catalog.TagIndex(store)
	names := make([]string, 0, len(index))
	for tag := range index {
		names = append(names, tag)
	}
	sort.Strings(names)
	for _, tag := range names {
		fmt.Printf("tag %-12s %v\n", tag, index[tag])
	}

	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("return 2:", catalog.Return(store, 2))
	fmt.Println("delete 4:", store.Delete(4))

	_, err := store.Get(4)
	fmt.Printf("get 4: %v | is ErrNotFound: %t\n", err, errors.Is(err, catalog.ErrNotFound))

	fmt.Println("borrow 9:", catalog.Borrow(store, 9))

	fmt.Println("final list:")
	printBooks(store.List())
}
