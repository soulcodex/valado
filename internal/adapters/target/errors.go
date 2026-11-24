package target

// FailureClass identifies the policy outcome or invocation outcome the caller
// must preserve for a target-resolution failure.
type FailureClass string

const (
	// ClassInvalidInvocation marks an unusable explicit destination or option.
	ClassInvalidInvocation FailureClass = "invalid-invocation"
	// ClassIncomplete marks a target that cannot be proven contained.
	ClassIncomplete FailureClass = "incomplete"
	// ClassInvalidPolicy marks a target whose policy file is unusable.
	ClassInvalidPolicy FailureClass = "invalid-policy"
)

// Failure is a path-safe target-resolution failure.
type Failure struct {
	class FailureClass
	code  string
	cause error
}

func newFailure(class FailureClass, code string, cause error) *Failure {
	return &Failure{class: class, code: code, cause: cause}
}

// Class returns the outcome class the caller must preserve.
func (f *Failure) Class() FailureClass { return f.class }

// Code returns the stable, path-safe failure code.
func (f *Failure) Code() string { return f.code }

// Error returns path-safe text suitable for user rendering.
func (f *Failure) Error() string { return "target: " + f.code }

// Unwrap returns the underlying cause for programmatic inspection.
func (f *Failure) Unwrap() error { return f.cause }
