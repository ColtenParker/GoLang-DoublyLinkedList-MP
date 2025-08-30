package main

import "fmt"

type Node[T any] struct {
	next  *Node[T]
	prev  *Node[T]
	value T
}

type LinkedList[T any] struct {
	head   *Node[T]
	length uint
}

func (ll *LinkedList[T]) index(idx uint) (T, bool) {
	// return value and "ok", indicating if index is valid
	if idx >= ll.length {
		var zero T
		return zero, false
	}
	current := ll.head
	for i := uint(0); i < idx; i++ {
		current = current.next
	}
	return current.value, true
}

func (ll *LinkedList[T]) append(value T) {
	// add to end of list
	newNode := &Node[T]{value: value}
	if ll.head == nil {
		ll.head = newNode
	} else {
		current := ll.head
		for current.next != nil {
			current = current.next
		}
		current.next = newNode
		newNode.prev = current
	}
	ll.length++

}

func (ll *LinkedList[T]) pop() T {
	// remove from end of list and return value
	if ll.head == nil {
		var zero T
		return zero
	} else if ll.head.next == nil {
		value := ll.head.value
		ll.head = nil
		ll.length--
		return value
	} else {
		current := ll.head
		for current.next != nil {
			current = current.next
		}
		value := current.value
		current.prev.next = nil
		current.prev = nil
		ll.length--
		return value
	}
}

func (ll *LinkedList[T]) printList() {
	// print all values in the list
	current := ll.head
	for current != nil {
		fmt.Print(current.value, " ")
		current = current.next
	}
	fmt.Println()
}

func main() {
	ll := LinkedList[int]{}

	// Append values
	ll.append(10)
	ll.append(20)
	ll.append(30)

	// Print list
	fmt.Print("List after appending: ")
	ll.printList() // Expected: 10 20 30

	// Pop a value
	popped := ll.pop()
	fmt.Println("Popped value:", popped) // Expected: 30

	// Print list again
	fmt.Print("List after popping: ")
	ll.printList() // Expected: 10 20

	// Index tests
	val, ok := ll.index(0)
	fmt.Println("Index 0:", val, "OK:", ok) // Expected: 10 true

	val, ok = ll.index(1)
	fmt.Println("Index 1:", val, "OK:", ok) // Expected: 20 true

	val, ok = ll.index(2)
	fmt.Println("Index 2:", val, "OK:", ok) // Expected: 0 false (out of bounds)
}
