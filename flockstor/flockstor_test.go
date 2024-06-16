package main

import "testing"

func TestDoSomething(t *testing.T) {
	x := doSomething(1)
	if x != 2 {
		t.Errorf("x should be 2")
	}
}
