package main

import (
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 1. WE have a libraary => a struct for the books
// 2.Api uses json format so we serialise our struct fields to json
// Point to be noted that the lowercase version of the fields will be serialised via json
type book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Quantity int    `json:"quantity"`
}

var books = []book{
	{
		ID:       "1",
		Title:    "The Alchemist",
		Author:   "Paulo Coelho",
		Quantity: 10,
	},
	{
		ID:       "2",
		Title:    "Atomic Habits",
		Author:   "James Clear",
		Quantity: 15,
	},
	{
		ID:       "3",
		Title:    "Clean Code",
		Author:   "Robert C. Martin",
		Quantity: 8,
	},
}

// Get request implementation
func Getbooks(c *gin.Context) {
	//4. This wull handle the dufferent routes for the books
	c.IndentedJSON(http.StatusOK, books)
	//ie the json we want to return is the slice books
}

func BooksbyID(c *gin.Context){
	id := c.Param("id") //Param is the path parameter
	book,err := GetBooksbyID(id);
	if(err != nil){
		c.IndentedJSON(http.StatusNotFound,gin.H{"message" : "Book not found"}) 
		//gin.h is a shprtcut allowin gus to write u=cusr=tom json it basically maps string and interfaces
		return 
	}
	c.IndentedJSON(http.StatusOK,book)
}

func CheckoutBooks(c *gin.Context){
	id,ok := c.GetQuery("id") //we used query parameter

	if(ok == false){
		c.IndentedJSON(http.StatusBadRequest,gin.H{"message" : "Missing id query parameter"})
	}
	book,err := GetBooksbyID(id)

	if(err != nil){
		c.IndentedJSON(http.StatusNotFound,gin.H{"message" : "Book not found"}) 
		return 
	}

	if(book.Quantity <= 0){
		c.IndentedJSON(http.StatusBadRequest,gin.H{"message" : "Book not available"}) 
		return 
	}
	book.Quantity -= 1;
	c.IndentedJSON(http.StatusOK,book)
}

func ReturnBook(c *gin.Context){
	id,ok := c.GetQuery("id") //we used query parameter again 

	if(ok == false){
		c.IndentedJSON(http.StatusBadRequest,gin.H{"message" : "Missing id query parameter"})
	}
	book,err := GetBooksbyID(id)

	if(err != nil){
		c.IndentedJSON(http.StatusNotFound,gin.H{"message" : "Book not found"}) 
		return 
	}
	book.Quantity+=1;
	c.IndentedJSON(http.StatusOK,book)
}

func GetBooksbyID(id string) (*book, error) {
	for i, b := range books {
		if b.ID == id {
			return &books[i], nil
		}
	}
	return nil,errors.New("Book Not found")
}

// The post request implemmentatin
func CreateBook(c *gin.Context) {
	var newBook book

	if err := c.BindJSON(&newBook); err != nil {
		return
	}
	books = append(books, newBook)
	c.IndentedJSON(http.StatusCreated, newBook)
}

func main() {
	//3. First we are goin gto setup our router in main fn which will handle the API routes
	router := gin.Default()
	router.GET("/books", Getbooks)
	router.GET("/books/:id",BooksbyID)
	router.POST("/books", CreateBook)
	router.PATCH("/checkout", CheckoutBooks) //Updating somethin gthat already exists => PATCh request
	router.PATCH("/return",ReturnBook)
	router.Run("localhost:8080")
}
