// entity - model

package author

type Author struct {
	Id    int
	Name  string
	Books []Book
}

// Book contains the book fields needed when an author is returned.
type Book struct {
	Id    int
	Title string
}
