package comic

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

var wg sync.WaitGroup

type ComicData struct {
	Num        int
	Link       string
	Title      string
	SafeTitle  string `json:safe_title,omitempty`
	Alt        string
	Year       string
	Month      string
	Day        string
	News       string
	Transcript string
	Img        string
}

func print(c ComicData) {
	fmt.Printf("%d\n%s\n%s\n", c.Num, c.Title, c.Transcript)
}

func Update() error {
	latest, err := http.Get("https://xkcd.com/info.0.json")
	if err != nil {
		return err
	}

	data := ComicData{}
	err = json.NewDecoder(latest.Body).Decode(&data)
	if err != nil {
		return err
	}

	for i := 1; i < data.Num+1; i++ {
		wg.Add(1)
		wg.Go(
			func() {
				defer wg.Done()
				if _, err := os.Stat(fmt.Sprintf("./comics/%d.json", i)); errors.Is(err, os.ErrNotExist) {
					file, err := os.Create(fmt.Sprintf("./comics/%d.json", i))
					if err != nil {
						return
					}
					defer file.Close()

					comic, err := http.Get(fmt.Sprintf("https://xkcd.com/%d/info.0.json", i))
					if err != nil {
						return
					}
					if comic.StatusCode != http.StatusOK {
						i--
						return
					}

					tmp := ComicData{}
					err = json.NewDecoder(comic.Body).Decode(&tmp)
					if err != nil {
						return
					}

					asdf, err := json.MarshalIndent(tmp, "", "\t")
					_, err = file.Write(asdf)
					if err != nil {
						return
					}
					fmt.Println(i)
				}
			})
	}
	wg.Wait()
	return nil
}

func Latest() error {
	files, err := os.ReadDir("./comics")
	if err != nil {
		return err
	}

	high := 1
	for _, v := range files {
		i := strings.TrimSuffix(v.Name(), ".json")
		val, err := strconv.Atoi(i)
		if err != nil {
			return err
		}
		if val > high {
			high = val
		}
	}

	file, err := os.ReadFile("./comics/" + strconv.Itoa(high) + ".json")
	if err != nil {
		return err
	}

	comic := ComicData{}
	err = json.NewDecoder(bytes.NewReader(file)).Decode(&comic)
	if err != nil {
		return err
	}

	print(comic)

	return nil
}

func Random() error {
	files, err := os.ReadDir("./comics")
	if err != nil {
		return err
	}

	high := 1
	for _, v := range files {
		i := strings.TrimSuffix(v.Name(), ".json")
		val, err := strconv.Atoi(i)
		if err != nil {
			return err
		}
		if val > high {
			high = val
		}
	}

	val := rand.Intn(high)

	file, err := os.ReadFile("./comics/" + strconv.Itoa(val) + ".json")
	if err != nil {
		return err
	}

	comic := ComicData{}
	err = json.NewDecoder(bytes.NewReader(file)).Decode(&comic)
	if err != nil {
		return err
	}

	print(comic)

	return nil
}

func Search(terms map[string]string) error {
	files, err := os.ReadDir("./comics")
	if err != nil {
		return err
	}

	for k, v := range terms {
		switch k {
		case "num":
			v2, err := strconv.Atoi(v)
			if err != nil {
				return err
			}
			ch := make(chan struct{found bool;comic ComicData})
			for _, i := range files {
				go func() {
					file, err := os.ReadFile("./comics/" + i.Name())
					if err != nil {
						ch <- struct{found bool; comic ComicData}{false, ComicData{}}
					}
					
					comic := ComicData{}
					json.NewDecoder(bytes.NewReader(file)).Decode(&comic)

					if comic.Num == v2 {
						ch <- struct{found bool; comic ComicData}{true, comic}
						return 
					}
					ch <- struct{found bool; comic ComicData}{false, ComicData{}}
				}()
			}
			for range files {
				res := <-ch
				if res.found == true {
					print(res.comic)
					return nil
				}
			}
			fmt.Println("Number not found")	
		case "title":
			if err != nil {
				return err
			}
			ch := make(chan struct{found bool;comic ComicData})
			for _, i := range files {
				go func() {
					file, err := os.ReadFile("./comics/" + i.Name())
					if err != nil {
						ch <- struct{found bool; comic ComicData}{false, ComicData{}}
					}
					
					comic := ComicData{}
					json.NewDecoder(bytes.NewReader(file)).Decode(&comic)

					if comic.Title == v {
						ch <- struct{found bool; comic ComicData}{true, comic}
						return 
					}
					ch <- struct{found bool; comic ComicData}{false, ComicData{}}
				}()
			}
			for range files {
				res := <-ch
				if res.found == true {
					print(res.comic)
					return nil
				}
			}
			fmt.Println("Title not found")	
		}
	}

	return nil
}
