// Package model holds the domain types shared by every layer (handler, service, repository, consumer).
package model

// ExampleCreatedQueue receives an Example after it is created.
const ExampleCreatedQueue = "example.created"

type Example struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
