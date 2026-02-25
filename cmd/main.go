package main

import (
	"fmt"
	queue "queue/internal"
)

func main() {
	q := queue.NewQueue()

	q.Enqueue(6)
	q.Enqueue(7)
	q.Enqueue("C")
	q.Enqueue(8)
	q.Enqueue("A")

	q.Print()

	val, _ := q.Dequeue()
	fmt.Println("Removed:", val)

	q.Print()

	val, _ = q.Dequeue()
	fmt.Println("Removed:", val)

	q.Print()

	val, _ = q.PeekHead()
	fmt.Println("First:", val)
	val, _ = q.PeekTail()
	fmt.Println("Last:", val)

	q.Print()
}
