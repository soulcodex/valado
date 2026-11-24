package aliasapp

import u "example.com/capability/internal/util"

func Use() string { return u.Allowed() }
