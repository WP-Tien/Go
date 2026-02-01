package book

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/WP-Tien/bookstore-app/cmd/file"
	"github.com/alexeyco/simpletable"
	"github.com/schollz/progressbar/v3"

	ic "github.com/branogarbo/imgcli/util"
	"github.com/gocolly/colly"
)

type book struct {
	Name      string
	Url       string
	Image     string
	Price     string
	Status    int8
	ScrapedAt time.Time
}

type Book []book

func (b *Book) FetchBooks() {
	var books []book

	c := colly.NewCollector(
		colly.AllowedDomains(Domain),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"),
	)

	// For handling pagination
	c.OnHTML("li.next a", func(e *colly.HTMLElement) {
		// Find the link to the next page
		nextPage := e.Attr("href")
		if nextPage != "" {
			// Visit the next page
			e.Request.Visit(nextPage)
		}
	})

	c.OnHTML("ol.row li.col-xs-6.col-sm-4.col-md-3.col-lg-3", func(e *colly.HTMLElement) {

		name := e.ChildText(".product_pod h3 a")
		url := e.ChildAttr(".image_container a", "href")
		image := e.ChildAttr(".image_container a img", "src")
		price := e.ChildText(".product_pod .product_price p.price_color")

		// handle image before storing
		image = strings.Replace(image, "../", "", 1)
		image = Url + image

		printConfig := ic.OutputConfig{
			Src:          image,
			OutputMode:   "ascii",
			AsciiPattern: " .:-=+*#%@'",
			OutputWidth:  5,
			IsUseWeb:     true,
		}

		PrintImg, _ := ic.OutputImage(printConfig)

		fmt.Printf("%v Book found: %v: %v\n", PrintImg, name, url)

		if name != "" || url != "" || image != "" || price != "" {
			book := book{
				Name:      name,
				Url:       url,
				Image:     image,
				Price:     price,
				Status:    1,
				ScrapedAt: time.Now(),
			}

			books = append(books, book)
		}
	})

	// Before making a request print "Visiting ..."
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("On requesting", r.URL.String())
	})

	// Visit the target website
	err := c.Visit(Url)
	if err != nil {
		fmt.Println("Error visiting website:", err)
	}

	// Create a progressbar then store
	fmt.Println("--------------------------------")
	fmt.Println("Book was storing...")
	bar := progressbar.Default(int64(len(books)))
	for i := 0; i < len(books); i++ {
		bar.Add(1)
		time.Sleep(1 * time.Millisecond)
	}

	file.Store(books, BookFile)
	fmt.Println("Done!")
}

func (b *Book) LoadBook() {
	if err := file.Load(b, BookFile); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func (b *Book) findBook(name string) {

}

func (b *Book) PrintBook() {
	table := simpletable.New()

	table.Header = &simpletable.Header{
		Cells: []*simpletable.Cell{
			{Align: simpletable.AlignCenter, Text: "#"},
			{Align: simpletable.AlignCenter, Text: "Image"},
			{Align: simpletable.AlignCenter, Text: "Name"},
			{Align: simpletable.AlignCenter, Text: "Price"},
			{Align: simpletable.AlignCenter, Text: "Status"},
			{Align: simpletable.AlignCenter, Text: "ScrapedAt"},
		},
	}

	for idx, item := range *b {
		idx++

		name := blue(item.Name)
		status := red(fmt.Sprintln("-"))
		if item.Status == 1 {
			status = green(fmt.Sprintln("\u2705"))
		}

		// image
		printConfig := ic.OutputConfig{
			Src:          item.Image,
			OutputMode:   "ascii",
			AsciiPattern: " .:-=+*#%@'",
			OutputWidth:  20,
			IsUseWeb:     true,
		}
		PrintImg, _ := ic.OutputImage(printConfig)

		r := []*simpletable.Cell{
			{Text: fmt.Sprintf("%d", idx)},
			{Text: PrintImg},
			{Text: name},
			{Text: fmt.Sprintf("%v", item.Price)},
			{Text: status},
			{Text: item.ScrapedAt.Format(time.RFC822)},
		}

		table.Body.Cells = append(table.Body.Cells, r)

		if idx == 20 {
			break
		}
	}

	table.Footer = &simpletable.Footer{
		Cells: []*simpletable.Cell{
			{Align: simpletable.AlignCenter, Span: 6, Text: red(fmt.Sprintf("You have %d books to read", len(*b)))},
		},
	}

	table.SetStyle(simpletable.StyleUnicode)
	fmt.Println(table.String())
}
