package target

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

var errDirectoryReplaced = errors.New("directory changed while opening it")

// Initializer adapts create-target resolution and exclusive policy-file
// creation to the init application port.
type Initializer struct{}

var _ applicationpolicy.PolicyCreator = Initializer{}

func (Initializer) Create(
	ctx context.Context,
	request applicationpolicy.TargetRequest,
	content []byte,
) (domainpolicy.RepositoryTarget, *applicationpolicy.Failure) {
	target, err := CreateTarget(ctx, Request{Root: request.Root, Config: request.Config})
	if err != nil {
		return domainpolicy.RepositoryTarget{}, portFailure(err, "target-unavailable")
	}
	if err := writeExclusive(ctx, target, content); err != nil {
		return domainpolicy.RepositoryTarget{}, portFailure(err, "destination-unwritable")
	}
	return target, nil
}

func writeExclusive(ctx context.Context, target domainpolicy.RepositoryTarget, content []byte) (err error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return newFailure(ClassIncomplete, "cancelled", ctxErr)
	}
	root, openErr := openTargetRoot(target.Root())
	if openErr != nil {
		return newFailure(ClassIncomplete, "root-unresolvable", openErr)
	}
	parent := root
	defer func() {
		err = errors.Join(err, closeRoots(parent, root))
	}()

	provenance := target.ConfigProvenance().String()
	if parentPath := path.Dir(provenance); parentPath != "." {
		opened, openErr := root.OpenRoot(parentPath)
		if openErr != nil {
			return newFailure(ClassIncomplete, "config-parent-unresolvable", openErr)
		}
		parent = opened
	}
	return createFile(ctx, parent, path.Base(provenance), content)
}

func createFile(ctx context.Context, directory *os.Root, name string, content []byte) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return newFailure(ClassIncomplete, "cancelled", ctxErr)
	}
	file, openErr := directory.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if openErr != nil {
		switch {
		case errors.Is(openErr, fs.ErrExist):
			return newFailure(ClassInvalidInvocation, "destination-exists", openErr)
		case errors.Is(openErr, fs.ErrPermission):
			return newFailure(ClassInvalidInvocation, "destination-unwritable", openErr)
		default:
			return newFailure(ClassIncomplete, "destination-unwritable", openErr)
		}
	}
	if _, writeErr := file.Write(content); writeErr != nil {
		// Remove-by-name could unlink a concurrently replaced file. Truncate
		// through the opened descriptor instead.
		truncateErr := file.Truncate(0)
		closeErr := file.Close()
		return newFailure(
			ClassIncomplete,
			"destination-unwritable",
			errors.Join(writeErr, truncateErr, closeErr),
		)
	}
	if closeErr := file.Close(); closeErr != nil {
		return newFailure(ClassIncomplete, "destination-unwritable", closeErr)
	}
	return nil
}

func openTargetRoot(root string) (*os.Root, error) {
	parentPath := filepath.Dir(root)
	if parentPath == root {
		return os.OpenRoot(root)
	}
	parent, err := os.OpenRoot(parentPath)
	if err != nil {
		return nil, err
	}
	base := filepath.Base(root)
	info, err := parent.Lstat(base)
	if err != nil {
		return nil, errors.Join(err, parent.Close())
	}
	if !info.IsDir() {
		return nil, errors.Join(errNotDirectory, parent.Close())
	}
	opened, err := openVerifiedDirectory(parent, base, info)
	if err != nil {
		return nil, errors.Join(err, parent.Close())
	}
	if err := parent.Close(); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	return opened, nil
}

func openVerifiedDirectory(parent *os.Root, name string, info os.FileInfo) (*os.Root, error) {
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	childInfo, err := child.Stat(".")
	if err != nil {
		return nil, errors.Join(err, child.Close())
	}
	if !os.SameFile(info, childInfo) {
		return nil, errors.Join(errDirectoryReplaced, child.Close())
	}
	return child, nil
}

func closeRoots(parent, root *os.Root) error {
	if parent == root {
		return root.Close()
	}
	return errors.Join(parent.Close(), root.Close())
}
