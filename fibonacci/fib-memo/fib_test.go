package main

import (
	"testing"
)

func TestMemoFib(t *testing.T){
	number := memo_fib(2, make(map[int]int))
	if number != 1 {
		t.Errorf("expected 1, but got %d", number)
	}
}


func TestMemoFib2(t *testing.T){
	number := memo_fib(4, make(map[int]int))
	if number != 3 {
		t.Errorf("expected 3, but got %d", number)
	}
}

//Add tests for cli options with stdout
//asserts