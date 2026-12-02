package main

import (
	"fmt"
	"os"
	"bufio"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
    if err != nil {
        panic(err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    scanner.Split(bufio.ScanWords)

    ids := make(map[int]int)
    var number int

    for scanner.Scan() {
    	number, err = strconv.Atoi(scanner.Text())
    	if err != nil {
    		panic(err)
    	}

      ids[number] += 1
    }

    var smallest[3]int
    ids[0] = 999

    for key, value := range ids {
      // fmt.Printf("%d = %d\n", key, value)
      if value < ids[smallest[0]] {
        smallest[2] = smallest[1]
        smallest[1] = smallest[0]
        smallest[0] = key
      } else if value < ids[smallest[1]] {
        smallest[2] = smallest[1]
        smallest[1] = key
      } else if value < ids[smallest[2]] {
        smallest[2] = key
      }
    }

    fmt.Println(smallest[0] * smallest[1] * smallest[2])
}