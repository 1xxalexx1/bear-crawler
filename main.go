package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type LoopData struct {
	resp          *http.Response
	err           error
	links         []string
	wholeText     string
	tokErr        error
	howManyBears  int
	bearSentences []string
	matches       []string
	file          *os.File
	fErr          error
}

type ProgConf struct {
	maxDepth int
	maxPages int
	delay    int
}

func main() {
	var data LoopData
	data.links = append(data.links, "https://en.wikipedia.org/wiki/Bear")
	data.file, data.fErr = os.Create("output.md")
	defer data.file.Close()
	// mainLoop(&data)
	proccessOnePage(&data, 0)
	for i, _ := range data.links {
		proccessOnePage(&data, i)
	}
}

var keywords = []string{"mammal", "forest", "honey", "grizzly", "polar", "black", "tree", "claw", "fur", "cub", "gay", "hibernation", "nature", "grizzlies", "hibernating", "hibernation", "hibernate", "animal", "animalistic", "ursid", "ursidae"}
var antiKeywords = []string{"chicago bears?", "bear markets?", "care bears?"}
var keywordRe = regexp.MustCompile(`(?i)(?:\b` + strings.Join(keywords, `s?\b)|(?:\b`) + `\b)`)
var antiKeywordRe = regexp.MustCompile(`(?i)\b(?:\b` + strings.Join(antiKeywords, `\b)|(?:\b`) + `)\b`)

func isAboutBear(sent string) bool {
	if keywordRe.MatchString(sent) && !(antiKeywordRe.MatchString(sent)) {
		return true
	}
	return false
}

func getResponse(url string) (*http.Response, error) {
	client := &http.Client{Timeout: 15 * time.Second}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "bear-crawler/0.1 (+https://github.com/1xxalexx1/bear-crawler)")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

var bearRe = regexp.MustCompile(`(?i)\bbears?\b`)
var sentenceSplit = regexp.MustCompile(`([.!?]+\s+)|(\r\n|\r|\n)|(?:\[\d+\])+\.?|[.!?](?:\[\d+\])`)

func tokenizerLoop(reader io.Reader) ([]string, string, error) {

	tokenizer := html.NewTokenizer(reader)
	var links []string
	var wholeText strings.Builder
	skip := false

	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			if tokenizer.Err() == io.EOF {
				return links, wholeText.String(), nil
			} else {
				return nil, "", tokenizer.Err()
			}
		case html.StartTagToken:
			t := tokenizer.Token()
			if t.Data == "style" || t.Data == "script" {
				skip = true
			}
			if t.Data == "a" {
				for _, a := range t.Attr {
					if a.Key == "href" {
						links = append(links, a.Val)
					}
				}
			}
		case html.TextToken:
			t := tokenizer.Token()
			if skip == false {
				wholeText.WriteString(t.Data)
			}
		case html.EndTagToken:
			t := tokenizer.Token()
			if t.Data == "style" || t.Data == "script" {
				skip = false
			}
		}
	}
}

func findBearSentences(wholeText string) []string {
	var bearSentences []string
	for _, s := range sentenceSplit.Split(wholeText, -1) {
		if bearRe.MatchString(s) {
			bearSentences = append(bearSentences, s)
		}
	}
	return bearSentences
}

func findMatches(bearSentences []string) []string {
	var matches []string

	for _, s := range bearSentences {
		if isAboutBear(s) {
			matches = append(matches, s)
		}
	}
	return matches
}

// func mainLoop(data *LoopData) {
// 	data.resp, data.err = getResponse(data.links[0])
//
// 	if data.err != nil {
// 		fmt.Println("fetch failed:", data.err)
// 	}
// 	defer data.resp.Body.Close()
// 	if data.resp.StatusCode != http.StatusOK {
// 		fmt.Println("bad status:", data.resp.Status)
// 	}
// 	var temp []string
// 	temp, data.wholeText, data.err = tokenizerLoop(data.resp.Body)
//
// 	for _, st := range temp {
// 		data.links = append(data.links, st)
// 	}
//
// 	for i, link := range data.links {
// 		fmt.Println("Link ", i+1)
// 		fmt.Fprintf(data.file, "# Link %v \n", i+1)
// 		if strings.HasPrefix(link, "http") {
// 			data.resp, data.err = getResponse(link)
//
// 			if data.err != nil {
// 				fmt.Println("fetch failed:", data.err)
// 			}
// 			defer data.resp.Body.Close()
// 			if data.resp.StatusCode != http.StatusOK {
// 				fmt.Println("bad status:", data.resp.Status)
// 			}
// 			data.links, data.wholeText, data.err = tokenizerLoop(data.resp.Body)
// 			if data.fErr == nil {
// 				fmt.Fprintf(data.file, "**Link:** %v \n", link)
// 				if data.err == nil {
// 					data.howManyBears = len(bearRe.FindAllString(data.wholeText, -1))
// 					data.bearSentences = findBearSentences(data.wholeText)
// 					data.matches = findMatches(data.bearSentences)
// 					fmt.Println("Bear count: ", data.howManyBears)
// 					fmt.Println("Sentence count that mentions the word bear: ", len(data.bearSentences))
// 					fmt.Println("Number of found links: ", len(data.links))
// 					fmt.Println("Number of matches: ", len(data.matches))
//
// 					fmt.Fprintf(data.file, "**Bear count:** %v \n", data.howManyBears)
// 					fmt.Fprintf(data.file, "**Sentence count that mentions the word bear:** %v \n", len(data.bearSentences))
// 					fmt.Fprintf(data.file, "**Number of found links:** %v \n", len(data.links))
// 					fmt.Fprintf(data.file, "**Number of matches:** %v \n", len(data.matches))
// 					fmt.Fprintf(data.file, "## Matches \n")
// 					for j, mat := range data.matches {
// 						fmt.Fprintf(data.file, "**Match %v:** %v \n", j+1, mat)
// 					}
// 				} else {
// 					fmt.Fprintf(data.file, "**Link has failed somewhere somehow:** %v** \n", data.err)
// 				}
// 			} else {
// 				fmt.Println("File could not be trunctated or created. Only log is in the terminal. ", data.fErr)
// 			}
// 		} else {
//
// 			fmt.Println("This link is not an http/s link.")
// 			fmt.Fprintf(data.file, "**Link:** %v \n", link)
// 			fmt.Fprintf(data.file, "Link was not http/s \n")
// 		}
// 		fmt.Println("______________________________________________")
// 	}
// }
//

func mainLoop(data *LoopData) {
	// needed to load all links on one page so it doesnt stall
	proccessOnePage(data, 0)
	for i, _ := range data.links {
		proccessOnePage(data, i)
	}
}

func proccessOnePage(data *LoopData, linkCount int) {
	fmt.Println("Link ", linkCount+1)
	fmt.Fprintf(data.file, "# Link %v \n", linkCount+1)
	if strings.HasPrefix(data.links[linkCount], "http") {
		data.resp, data.err = getResponse(data.links[linkCount])

		if data.err != nil {
			fmt.Println("fetch failed:", data.err)
			return
		}
		defer data.resp.Body.Close()
		if data.resp.StatusCode != http.StatusOK {
			fmt.Println("bad status:", data.resp.Status)
		}
		var tempLinks []string
		tempLinks, data.wholeText, data.err = tokenizerLoop(data.resp.Body)
		data.links = append(data.links, tempLinks...)
		if data.fErr == nil {
			fmt.Fprintf(data.file, "**Link:** %v \n", data.links[linkCount])
			if data.err == nil {
				data.howManyBears = len(bearRe.FindAllString(data.wholeText, -1))
				data.bearSentences = findBearSentences(data.wholeText)
				data.matches = findMatches(data.bearSentences)
				fmt.Println("Bear count: ", data.howManyBears)
				fmt.Println("Sentence count that mentions the word bear: ", len(data.bearSentences))
				fmt.Println("Number of found links: ", len(data.links))
				fmt.Println("Number of matches: ", len(data.matches))

				fmt.Fprintf(data.file, "**Bear count:** %v \n", data.howManyBears)
				fmt.Fprintf(data.file, "**Sentence count that mentions the word bear:** %v \n", len(data.bearSentences))
				fmt.Fprintf(data.file, "**Number of found links:** %v \n", len(data.links))
				fmt.Fprintf(data.file, "**Number of matches:** %v \n", len(data.matches))
				fmt.Fprintf(data.file, "## Matches \n")
				for j, mat := range data.matches {
					fmt.Fprintf(data.file, "**Match %v:** %v \n", j+1, mat)
				}
			} else {
				fmt.Fprintf(data.file, "**Link has failed somewhere somehow:** %v** \n", data.err)
				return
			}
		} else {
			fmt.Println("File could not be trunctated or created. Only log is in the terminal. ", data.fErr)
		}
	} else {

		fmt.Println("This link is not an http/s link.")
		fmt.Fprintf(data.file, "**Link:** %v \n", data.links[linkCount])
		fmt.Fprintf(data.file, "Link was not http/s \n")
		return
	}
	fmt.Println("______________________________________________")

}
