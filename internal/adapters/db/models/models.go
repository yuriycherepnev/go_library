package models

type Author struct {
	ID    int    `gorm:"column:id;primaryKey"`
	Name  string `gorm:"column:name"`
	Books []Book `gorm:"many2many:book_author"`
}

func (Author) TableName() string { return "author" }

type Book struct {
	ID       int      `gorm:"column:id;primaryKey"`
	Title    string   `gorm:"column:title"`
	ReaderID *int     `gorm:"column:reader_id"`
	Reader   *Reader  `gorm:"foreignKey:ReaderID;references:ID"`
	Authors  []Author `gorm:"many2many:book_author"`
}

func (Book) TableName() string { return "book" }

type Reader struct {
	ID   int    `gorm:"column:id;primaryKey"`
	Name string `gorm:"column:name"`
}

func (Reader) TableName() string { return "reader" }
