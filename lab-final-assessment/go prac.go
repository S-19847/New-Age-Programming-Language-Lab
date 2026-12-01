package main

import "fmt"

func main() {

	var n int
	fmt.Print("Enter number of elements: ")
	fmt.Scan(&n)

	// Read elements into slice
	nums := make([]int, n)

	fmt.Println("Enter elements:")
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Println("Original Slice:", nums)

	// Find largest and smallest
	largest := nums[0]
	smallest := nums[0]

	for _, value := range nums {
		if value > largest {
			largest = value
		}
		if value < smallest {
			smallest = value
		}
	}

	fmt.Println("Largest Element:", largest)
	fmt.Println("Smallest Element:", smallest)

	// Count occurrences using map
	count := make(map[int]int)

	for _, value := range nums {
		count[value]++
	}

	fmt.Println("Element Frequencies:")
	for key, value := range count {
		fmt.Println(key, "occurs", value, "time(s)")
	}

	// Delete element by index
	var index int
	fmt.Print("Enter index to remove: ")
	fmt.Scan(&index)

	if index < 0 || index >= len(nums) {
		fmt.Println("Invalid index")
	} else {
		nums = append(nums[:index], nums[index+1:]...)
		fmt.Println("Updated Slice:", nums)
	}
}