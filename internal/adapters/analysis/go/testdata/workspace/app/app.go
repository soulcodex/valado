package app

import (
	"example.com/dep"
	"example.com/worksub/pkg"
)

func Value() string { return dep.Value() + pkg.Value() }
