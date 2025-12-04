package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/NicolasLiz/xkcd/internal/comic"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "update":
			err := comic.Update()
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		case "latest":
			err := comic.Latest()
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		case "random":
			err := comic.Random()
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		case "search":
			terms := make(map[string]string)
			if len(os.Args) > 2 {
				for i := 2; i < len(os.Args); i++ {
					kv := strings.Split(os.Args[i], ":")
					terms[kv[0]] = kv[1]
				}

				err := comic.Search(terms)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("No search arguments")
				os.Exit(0)
			}
		}
	}
}
