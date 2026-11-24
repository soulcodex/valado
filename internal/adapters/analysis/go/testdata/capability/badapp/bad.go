package badapp

import u "example.com/capability/internal/util"

func Uses() {
	_ = u.Thing{}
	_ = u.Thing{}.Method()
	_ = u.Value
	_ = u.Constant
}
