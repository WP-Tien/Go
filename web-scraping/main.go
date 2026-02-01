package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"

	ic "github.com/branogarbo/imgcli/util"
	"github.com/gocolly/colly"
)

// definr some data structures
// to store the scraped data
type Models struct {
	Url, Image, Name, Rank string
}

// initialize the struct slices
var models []Models

func main() {
	// You can initialize a Collector object with the NewCollector() function:
	c := colly.NewCollector(
		colly.AllowedDomains("missav.ws"),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"), // Example user agent
	)

	// Select HTML elements with Colly
	// iterating over the list of industry card
	c.OnHTML(".max-w-full.p-8.text-nord4.bg-nord1.rounded-lg ul li", func(e *colly.HTMLElement) {

		// data extraction logic ...
		url := e.ChildAttr(".space-y-4 a.text-nord13", "href")
		image := e.ChildAttr(".space-y-4 img.object-cover.object-top.w-full.h-full", "src")
		name := e.ChildText(".space-y-4 h4.text-nord13.truncate")
		rank := e.ChildText(".space-y-2 span")

		printConfig := ic.OutputConfig{
			Src:          image,
			OutputMode:   "ascii",
			AsciiPattern: " .:-=+*#%@'",
			OutputWidth:  70,
			IsUseWeb:     true,
		}

		PrintImg, _ := ic.OutputImage(printConfig)

		// Printout
		fmt.Println("--------------------------------")
		fmt.Println(PrintImg)
		fmt.Printf("Link found: %v: %v\n", name, rank)

		// Filter out unwanted data

		if url != "" || image != "" || name != "" || rank != "" {
			// Initialize a new Models instance
			model := Models{
				Url:   url,
				Image: image,
				Name:  name,
				Rank:  rank,
			}

			// add the models instance to the list
			// of scraped models
			models = append(models, model)
		}
	})

	// Before making a request print "Visiting ..."
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("On requesting", r.URL.String())
	})

	// Visit the target website
	err := c.Visit("https://missav.ws/")
	if err != nil {
		fmt.Println("Error visiting website:", err)
	}

	// Use Colly to connect to the target page with:
	c.Visit("https://missav.ws/en/actresses/ranking")

	// --- export to CSV ---

	// open the output CSV file
	file, err := os.Create("models.csv")
	// if the file creaition fails
	if err != nil {
		log.Fatalln("Failed to create the output CSV file", err)
	}

	// release the resource allocated to handle
	// the file before ending the execution
	defer file.Close()

	// create a CSV file writer
	writer := csv.NewWriter(file)
	// release the resources associated with the
	// file writer before ending the execution
	defer writer.Flush()

	// add the header row to the CSV
	headers := []string{
		"url",
		"image",
		"name",
		"Rank",
	}
	writer.Write(headers)

	// store each Models product in the output CSV file
	for _, model := range models {
		// convert the model instance to a slice of strings
		record := []string{
			model.Url,
			model.Image,
			model.Name,
			model.Rank,
		}

		// add a new CSV record
		writer.Write(record)
	}

	// --- export to JSON ---
	jsonFile, jsonErr := os.Create("models.json")
	if jsonErr != nil {
		log.Fatalln("Failed to create the output JSON file", jsonErr)
	}
	defer jsonFile.Close()
	// convert industries to an indented JSON string
	jsonString, _ := json.MarshalIndent(models, " ", " ")

	// write the JSON string to file
	jsonFile.Write(jsonString)
}
