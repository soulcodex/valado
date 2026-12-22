package typescript

import domainpolicy "github.com/soulcodex/valado/internal/domain/policy"

func isLowerHex64(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, char := range value {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return false
		}
	}
	return true
}

func isLogicalPath(value string) bool {
	_, err := domainpolicy.NewLogicalPath(value)
	return err == nil
}

func isRootOrLogicalPath(value string) bool {
	return value == "." || isLogicalPath(value)
}
