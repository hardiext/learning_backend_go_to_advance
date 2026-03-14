package main

import (
	"errors"
	"fmt"
	"log"
)

type Truck struct {
	id    string
	cargo int
}

var (
	ErrTruckNotFound = errors.New("truck not found")
)

func (t *Truck) LoadCargo() error {
	fmt.Printf("Loading cargo into %s\n", t.id)
	return nil
}

func (t *Truck) UnloadCargo() error {
	fmt.Printf("Unloading cargo from %s\n", t.id)
	return nil
}

func processTruck(truck Truck) error {
	fmt.Printf("Processing truck: %s\n", truck.id)

	if err := truck.LoadCargo(); err != nil {
		return fmt.Errorf("error loading cargo: %w", err)
	}

	if err := truck.UnloadCargo(); err != nil {
		return fmt.Errorf("error unloading cargo: %w", err)
	}

	return nil
}

func main() {
	trucks := []Truck{
		{id: "Truck-1"},
		{id: "Truck-2"},
		{id: "Truck-3"},
	}

	for _, truck := range trucks {
		fmt.Printf("Truck %s arrived.\n", truck.id)

		if err := processTruck(truck); err != nil {
			log.Println("Error processing truck:", err)
			continue
		}

		fmt.Printf("Truck %s finished processing\n\n", truck.id)
	}
}
