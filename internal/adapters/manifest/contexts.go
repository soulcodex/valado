package manifest

import (
	"fmt"
	"strconv"
	"time"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func compileExceptions(source *sourceDocument, definitions []exceptionDocument, now time.Time) ([]domainpolicy.Exception, *Failure) {
	exceptions := make([]domainpolicy.Exception, 0, len(definitions))
	for index, definition := range definitions {
		path := []string{"exceptions", strconv.Itoa(index)}
		id, err := domainpolicy.NewExceptionID(definition.ID)
		if err != nil {
			return nil, source.failure(append(path, "id"), "invalid-exception", err.Error(), err)
		}
		sourceName, err := domainpolicy.NewComponentName(definition.Source)
		if err != nil {
			return nil, source.failure(append(path, "source"), "invalid-exception", err.Error(), err)
		}
		dependency, err := domainpolicy.NewDependencyRef(definition.Dependency)
		if err != nil {
			return nil, source.failure(append(path, "dependency"), "invalid-exception", err.Error(), err)
		}
		exception, err := domainpolicy.NewException(id, sourceName, dependency,
			definition.Reason, definition.Owner, definition.Reference, definition.ExpiresOn)
		if err != nil {
			return nil, source.failure(path, "invalid-exception", err.Error(), err)
		}
		if !exception.ActiveAt(now) {
			return nil, source.failure(append(path, "expires_on"), "exception-expired",
				fmt.Sprintf("exception %q has expired", id), nil)
		}
		exceptions = append(exceptions, exception)
	}
	return exceptions, nil
}

func compileContexts(source *sourceDocument, values *[]string, components []domainpolicy.Component) (domainpolicy.Contexts, *Failure) {
	if values == nil {
		return domainpolicy.InferContexts(), nil
	}
	contexts := make([]domainpolicy.ContextName, 0, len(*values))
	for index, value := range *values {
		name, err := domainpolicy.NewContextName(value)
		if err != nil {
			return domainpolicy.Contexts{}, source.failure([]string{"contexts", strconv.Itoa(index)},
				"invalid-contexts", err.Error(), err)
		}
		contexts = append(contexts, name)
	}
	declared, err := domainpolicy.DeclareContexts(contexts)
	if err != nil {
		return domainpolicy.Contexts{}, source.failure([]string{"contexts"}, "invalid-contexts", err.Error(), err)
	}
	if !hasContextCapture(components) {
		return domainpolicy.Contexts{}, source.failure([]string{"contexts"}, "invalid-contexts",
			"declared contexts require a path selector with a context capture", nil)
	}
	return declared, nil
}

func hasContextCapture(components []domainpolicy.Component) bool {
	for _, component := range components {
		if component.IsExactImport() {
			continue
		}
		for _, selector := range component.Selectors() {
			for _, capture := range selector.Captures() {
				if capture.String() == "context" {
					return true
				}
			}
		}
	}
	return false
}
