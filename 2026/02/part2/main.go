package main

import (
	"fmt"
	"os"
	"bufio"
)

func main() {
	file, err := os.Open("input.txt")
  if err != nil {
      panic(err)
  }
  defer file.Close()

  scanner := bufio.NewScanner(file)
  scanner.Split(bufio.ScanWords)

  scanner.Scan()
  distance := 6 * len(scanner.Text()) - 5

  fmt.Println(distance)
}