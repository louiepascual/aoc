package main

import (
	"fmt"
	"os"
	"bufio"
)

type Node struct {
  data string
  next *Node
}

type LinkedList struct {
  head *Node
  tail *Node
}

func (ll *LinkedList) InsertAtBeginning(data string) {
  newNode := &Node{data: data}
  if ll.head == nil {
    ll.head = newNode
    ll.tail = newNode
  } else {
    newNode.next = ll.head
    ll.head = newNode
  }
}

func (ll *LinkedList) InsertAtEnd(data string) {
    newNode := &Node{data: data}
    if ll.head == nil {
        ll.head = newNode
        ll.tail = newNode
    } else {
        ll.tail.next = newNode
        ll.tail = newNode
    }
}

func main() {
	file, err := os.Open("input.txt")
  if err != nil {
      panic(err)
  }
  defer file.Close()

  scanner := bufio.NewScanner(file)
  scanner.Split(bufio.ScanRunes)

  ll := LinkedList{}
  ll.InsertAtEnd("r")
  ll.InsertAtEnd("o")
  ll.InsertAtEnd("y")
  ll.InsertAtEnd("g")
  ll.InsertAtEnd("b")
  ll.InsertAtEnd("v")
  ll.tail.next = ll.head

  current := ll.head
  distance := 0

  for scanner.Scan() {
    current = current.next
    distance += 1

    waypoint := scanner.Text()
    for waypoint != current.data {
      current = current.next
      distance += 1
    }
  }

  fmt.Println(distance)
}