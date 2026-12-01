package main

import (
	"errors"
	"fmt"
	"strings"
)

// Item represents a single product entry in our inventory.
type Item struct {
	ID       string
	Name     string
	Quantity int
	Price    float64
}

// inventory acts as our in-memory storage slice.
var inventory []Item