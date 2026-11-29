package goadapter

import "os"

func hermeticEnvironment(gowork string) []string {
	var environment []string
	for _, key := range []string{"HOME", "PATH", "TMPDIR", "TEMP", "TMP"} {
		if value, ok := os.LookupEnv(key); ok {
			environment = append(environment, key+"="+value)
		}
	}
	return append(environment,
		"GOENV=off",
		"GOFLAGS=",
		"GOPROXY=off",
		"GOSUMDB=off",
		"GOTOOLCHAIN=local",
		"GOPACKAGESDRIVER=off",
		"GOWORK="+gowork,
	)
}
