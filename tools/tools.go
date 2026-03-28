//go:build tools

package tools

import (
	_ "golang.org/x/text/unicode/bidi" // giữ trong go.sum cho swag (go list khi generate swagger)
)
