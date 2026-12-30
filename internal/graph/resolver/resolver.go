package resolver

import "github.com/TechBuilder-360/Rental-API/cmd/api/runtime"

//go:generate sh -c "cd ../../.. && go tool gqlgen generate"

// Resolver is the root resolver. It holds the dependencies shared by all resolvers.
// This file will not be regenerated automatically.
type Resolver struct {
	Services *runtime.RegisteredService
}
