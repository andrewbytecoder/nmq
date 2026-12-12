package network

import (
	"fmt"
	"net"
	"strings"
)

const DefaultVIPPrefixLength = 24

// ValidateVIPWithMasters verifies that a configured IPv4 VIP belongs to the
// same subnet as every Master address. An empty VIP is intentionally allowed.
func ValidateVIPWithMasters(field, vip string, masterIPs []string) error {
	vip = strings.TrimSpace(vip)
	if vip == "" {
		return nil
	}
	vipIP := net.ParseIP(vip)
	if vipIP == nil || vipIP.To4() == nil {
		return fmt.Errorf("%s %s is not a valid IPv4 address", field, vip)
	}
	if len(masterIPs) == 0 {
		return fmt.Errorf("%s %s cannot be validated because no Master external IP is configured", field, vip)
	}
	vipNetwork := vipIP.Mask(net.CIDRMask(DefaultVIPPrefixLength, 32))
	for _, masterIPText := range masterIPs {
		masterIPText = strings.TrimSpace(masterIPText)
		masterIP := net.ParseIP(masterIPText)
		if masterIP == nil || masterIP.To4() == nil {
			return fmt.Errorf("Master external IP %s is not a valid IPv4 address", masterIPText)
		}
		if !vipNetwork.Equal(masterIP.Mask(net.CIDRMask(DefaultVIPPrefixLength, 32))) {
			return fmt.Errorf("%s %s is not in the same /%d subnet as Master external IP %s",
				field, vip, DefaultVIPPrefixLength, masterIPText)
		}
	}
	return nil
}
