package domain

import "errors"

var (
	ErrInvalidNamespace   = errors.New("invalid namespace")
	ErrNamespaceNotFound  = errors.New("namespace not found")
	ErrForbidden          = errors.New("forbidden")
	ErrClusterUnavailable = errors.New("cluster unavailable")
	ErrInternal           = errors.New("internal error")
)

func IsInvalidNamespace(err error) bool {
	return errors.Is(err, ErrInvalidNamespace)
}

func IsNamespaceNotFound(err error) bool {
	return errors.Is(err, ErrNamespaceNotFound)
}

func IsForbidden(err error) bool {
	return errors.Is(err, ErrForbidden)
}

func IsClusterUnavailable(err error) bool {
	return errors.Is(err, ErrClusterUnavailable)
}
