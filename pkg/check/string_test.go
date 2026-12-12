package check_test

import (
	"fmt"
	"testing"

	"github.com/andrewbytecoder/nmq/pkg/check"
)

func TestValidateProductName(t *testing.T) {
	tests := []struct {
		name        string
		productName string
		expectError bool
		description string
	}{
		{"Valid hyphenated name", "my-product", false, "符合规则的产品名"},
		{"Valid alphanumeric", "app123", false, "只包含小写字母和数字"},
		{"Valid multiple hyphens", "service-name-123", false, "包含多个连字符"},
		{"Single letter", "a", false, "单个小写字母"},
		{"Contains uppercase", "My-Product", true, "包含大写字母"},
		{"Starts with number", "123product", true, "以数字开头"},
		{"Ends with hyphen", "product-", true, "以连字符结尾"},
		{"Consecutive hyphens", "prod--name", true, "包含连续连字符"},
		{"Contains dot", "product.name", true, "包含不允许的特殊字符"},
		{"Starts with hyphen", "-product", true, "以连字符开头"},
		{"Empty string", "", true, "空字符串"},
		{"Contains underscore", "product_name", true, "包含下划线"},
		{"Multiple segments", "a-b-c-d-e", false, "多段连接"},
		{"Long valid name", "abcdefghijklmnopqrstuvwxyz0123456789", false, "长有效名称"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := check.ValidateProductName(tt.productName)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for input '%s' (%s), but got none",
						tt.productName, tt.description)
				}

				expectedMsg := fmt.Sprintf("product name %s is invalid", tt.productName)
				if err.Error() != expectedMsg {
					t.Errorf("Expected error message '%s', but got '%s'",
						expectedMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input '%s' (%s): %v",
						tt.productName, tt.description, err)
				}
			}
		})
	}
}
