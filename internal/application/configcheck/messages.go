package configcheck

import (
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func safeFinding(
	state domainanalysis.ResultState,
	codeValue, messageValue string,
	location *Location,
) (Finding, error) {
	code, err := domainanalysis.NewCode(codeValue)
	if err != nil {
		return Finding{}, err
	}
	message, err := domainanalysis.NewMessage(messageValue)
	if err != nil {
		return Finding{}, err
	}
	return NewFinding(FindingInput{
		State:    state,
		Code:     code,
		Message:  message,
		Location: location,
	})
}
