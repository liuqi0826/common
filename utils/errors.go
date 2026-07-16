package utils

import (
	"errors"
	"fmt"
)

// Wrap 为 err 附加消息；err 为 nil 时返回 nil。
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	if message == "" {
		return err
	}
	return fmt.Errorf("%s: %w", message, err)
}

// Wrapf 格式化包装错误。
func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}

// Join 合并多个错误（过滤 nil），等价于 errors.Join。
func Join(errs ...error) error {
	return errors.Join(errs...)
}

// Is 判断错误链是否匹配 target。
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As 错误链类型断言。
func As(err error, target any) bool {
	return errors.As(err, target)
}

// Must 在 err != nil 时 panic。
func Must(err error) {
	if err != nil {
		panic(err)
	}
}

// MustValue 在 err != nil 时 panic，否则返回 v。
func MustValue[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Ignore 显式丢弃错误（用于表达意图）。
func Ignore(_ error) {}

// FirstError 返回 errs 中第一个非 nil。
func FirstError(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
