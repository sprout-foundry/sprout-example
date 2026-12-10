package example

import "testing"

func TestGreet(t *testing.T) {
	if Greet("") != "Hello, stranger!" {
		t.Errorf("Greet(\"\") = %q, want %q", Greet(""), "Hello, stranger!")
	}
	if Greet("Ada") != "Hello, Ada!" {
		t.Errorf("Greet(\"Ada\") = %q, want %q", Greet("Ada"), "Hello, Ada!")
	}
}
