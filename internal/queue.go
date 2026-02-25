package queue

import (
	"errors"
	"fmt"
)

type Queue struct {
	head *Node
	tail *Node
	size int
}

func NewQueue() *Queue {
	return &Queue{}
}

func (queue *Queue) Enqueue(value any) {
	newNode := &Node{value: value}
	if queue.tail == nil {
		queue.head = newNode
		queue.tail = newNode
	} else {
		queue.tail.next = newNode
		queue.tail = newNode
	}

	queue.size++
}

func (queue *Queue) Dequeue() (any, error) {
	if queue.IsEmpty() {
		return nil, errors.New("queue is empty")
	}

	headValue := queue.head.value
	queue.head = queue.head.next

	if queue.head == nil {
		queue.tail = nil
	}

	queue.size--
	return headValue, nil
}

func (queue *Queue) IsEmpty() bool {
	return queue.size == 0
}

func (queue *Queue) Size() int {
	return queue.size
}

func (queue *Queue) PeekHead() (any, error) {
	if queue.IsEmpty() {
		return nil, errors.New("queue is empty")
	}
	return queue.head.value, nil
}

func (queue *Queue) PeekTail() (any, error) {
	if queue.IsEmpty() {
		return nil, errors.New("queue is empty")
	}
	return queue.tail.value, nil
}

func (queue *Queue) Print() {
	current := queue.head
	for current != nil {
		fmt.Print(current.value)
		if current.next != nil {
			fmt.Print(" -> ")
		}
		current = current.next
	}
	fmt.Println("")
}
