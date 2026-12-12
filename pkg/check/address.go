package check

import (
	"errors"
	"fmt"
	"net"
	"strconv"
)

// ValidateAddressPort 验证地址字符串是否合法，端口号必须为数字，必须以 :分割，且端口号范围需要保证在 (0-65535]
func ValidateAddressPort(addr string) error {
	if addr == "" {
		return errors.New("address is empty")
	}

	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("port %s is invalid, must be an integer", portStr)
	}

	if port <= 0 || port > 65535 {
		return fmt.Errorf("port %d is invalid, must be in range (0,65535]", port)
	}

	return nil
}
