package sameapp

import "example.com/capability/internal/other"

func Use() string { return other.Allowed() }
