package author

type CreateAuthorDTO struct {
	Name string `json:"name"`
}

type UpdateAuthorDTO struct {
	Id   int    `json:"uuid"`
	Name string `json:"name"`
}

type DeleteAuthorDTO struct {
	Id int `json:"uuid"`
}

type AuthorResponseDTO struct {
	Id    int              `json:"id"`
	Name  string           `json:"name"`
	Books []BookSummaryDTO `json:"books"`
}

type BookSummaryDTO struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}
