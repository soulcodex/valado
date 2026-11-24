package siblingapp

import "example.com/capability/internal/sibling"

func Use() string { return sibling.Allowed() }
