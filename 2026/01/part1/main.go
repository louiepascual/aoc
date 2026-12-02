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

    var biggest[3]int
    ids[0] = 0

    for key, value := range ids {
      // fmt.Printf("%d = %d\n", key, value)
      if value > ids[biggest[0]] {
        biggest[2] = biggest[1]
        biggest[1] = biggest[0]
        biggest[0] = key
      } else if value > ids[biggest[1]] {
        biggest[2] = biggest[1]
        biggest[1] = key
      } else if value > ids[biggest[2]] {
        biggest[2] = key
      }
    }

    fmt.Println(biggest[0] * biggest[1] * biggest[2])
}