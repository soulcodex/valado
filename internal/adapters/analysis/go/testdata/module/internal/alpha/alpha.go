package alpha

import (
	"fmt"

	"example.com/module/internal/beta"
)

func Value() string { return fmt.Sprint(beta.Value()) }
