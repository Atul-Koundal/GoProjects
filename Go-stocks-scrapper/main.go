package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"

	"github.com/gocolly/colly"
)

type Stock struct{
	company,price,change string
}

func main(){
	tickers := []string{
    "AAPL",  // Apple
    "MSFT",  // Microsoft
    "GOOGL", // Alphabet
    "AMZN",  // Amazon
    "TSLA",  // Tesla
	}
	
	stocks := [] Stock //require bunch of structs for all these tickers

	c := colly.NewCollector() //Create a new instance of colly

	c.OnRequest(func(r *colly.Request){
		fmt.Println("Visiting",r.URL) //Thsi UR is going to have the base URL also our ticker
	})
	c.OnError(func(_ *colly.Response,err error){
		log.Println("Something went wrong",err)
	})

	c.OnHTML("div#quote-header-info",func(e *colly.HTMLElement){
		stock := Stock()

		stock.company = e.ChildText("h1")
		fmt.Println("Company:",stock.company)
		stock.price = e.ChildText("fin-stream[data-field='regularMarketPrice']")
		fmt.Println("Price",stock.price)
		stock.change = e.ChildText("fin-stream[data-field='regularMarketChangePercent']")
		fmt.Println("Change:",stock.change)

		stocks = append(stocks,stock)
	}) //This handles the actual visiting and scrapping these are actual div/places that are provided
	c.Wait() //WE want to make sure everything is scrapped before writing any info to the csv

	for _,t := range tickers{
	c.Visit("https://finance.yahoo.com/quote" + t + "/")
	}
	fmt.Println(stocks)

	file ,err := os.Create("stocks.csv")
	if(err != nil){
		log.Fatalln("Failed to create the output CSV file",err)
	}
	defer file.Close()
	writer := csv.NewWriter(file) //Initialise new writer to write in csv
	
}