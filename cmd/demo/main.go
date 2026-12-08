package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-environment-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "sample", Priority: 5},
		{ID: "secondary", Action: "sample", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Environmental operations: %v\n", result.Accepted)
}
