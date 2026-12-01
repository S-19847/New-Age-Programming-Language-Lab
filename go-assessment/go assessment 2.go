// AddItem validates a new item and adds it to the inventory slice.
func AddItem(newItem Item) error {
	if strings.TrimSpace(newItem.ID) == "" {
		return errors.New("item ID cannot be empty")
	}
	if strings.TrimSpace(newItem.Name) == "" {
		return errors.New("item name cannot be empty")
	}
	if newItem.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}
	if newItem.Price < 0 {
		return errors.New("price cannot be negative")
	}

	// Check for duplicate IDs
	for _, existing := range inventory {
		if existing.ID == newItem.ID {
			return fmt.Errorf("item with ID '%s' already exists", newItem.ID)
		}
	}

	inventory = append(inventory, newItem)
	return nil
}

// UpdateItem modifies the quantity and price of an existing item by ID.
func UpdateItem(id string, newQty int, newPrice float64) error {
	if newQty < 0 || newPrice < 0 {
		return errors.New("quantity and price must be zero or greater")
	}

	for i, item := range inventory {
		if item.ID == id {
			inventory[i].Quantity = newQty
			inventory[i].Price = newPrice
			return nil
		}
	}

	return fmt.Errorf("item with ID '%s' not found", id)
}

// RemoveItem deletes an item from the slice by its ID.
func RemoveItem(id string) error {
	for i, item := range inventory {
		if item.ID == id {
			inventory = append(inventory[:i], inventory[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("cannot remove: item with ID '%s' not found", id)
}