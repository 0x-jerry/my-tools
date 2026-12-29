//go:build !windows

package platform

import "errors"

func NewInjector() Injector { return unsupportedInjector{} }

type unsupportedInjector struct{}

func (unsupportedInjector) Type(uintptr, string) error {
	return errors.New("asr: text injection is only supported on Windows")
}
