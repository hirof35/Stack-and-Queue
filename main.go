package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Stack struct {
	items []string
}

func (s *Stack) Push(v string) {
	s.items = append(s.items, v)
}

func (s *Stack) Pop() (string, bool) {
	if len(s.items) == 0 {
		return "", false
	}
	idx := len(s.items) - 1
	val := s.items[idx]
	s.items = s.items[:idx]
	return val, true
}

func (s *Stack) Peek() (string, bool) {
	if len(s.items) == 0 {
		return "", false
	}
	return s.items[len(s.items)-1], true
}

type Queue struct {
	items []string
	head  int
}

func (q *Queue) Push(v string) {
	q.items = append(q.items, v)
}

func (q *Queue) Pop() (string, bool) {
	if q.head >= len(q.items) {
		return "", false
	}
	val := q.items[q.head]
	q.head++
	if q.head*2 > len(q.items) {
		q.items = append([]string(nil), q.items[q.head:]...)
		q.head = 0
	}
	return val, true
}

func (q *Queue) Peek() (string, bool) {
	if q.head >= len(q.items) {
		return "", false
	}
	return q.items[q.head], true
}

func main() {
	stack := &Stack{}
	queue := &Queue{}

	fmt.Println("Commands: PUSH <val> | POP | PEEK | EXIT")
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}

		cmd := strings.ToUpper(fields[0])
		switch cmd {
		case "EXIT":
			return
		case "PUSH":
			if len(fields) < 2 {
				fmt.Println("Usage: PUSH <val>")
				continue
			}
			val := strings.Join(fields[1:], " ")
			stack.Push(val)
			queue.Push(val)
			fmt.Printf("Pushed: %s\n", val)
		case "POP":
			sVal, sOk := stack.Pop()
			qVal, qOk := queue.Pop()
			if !sOk || !qOk {
				fmt.Println("Empty")
			} else {
				fmt.Printf("Stack POP: %s | Queue POP: %s\n", sVal, qVal)
			}
		case "PEEK":
			sVal, sOk := stack.Peek()
			qVal, qOk := queue.Peek()
			if !sOk || !qOk {
				fmt.Println("Empty")
			} else {
				fmt.Printf("Stack PEEK: %s | Queue PEEK: %s\n", sVal, qVal)
			}
		default:
			fmt.Println("Unknown command")
		}
	}
}
