package netx

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

// TelnetPort 访问端口是否通
// protocol支持以下：
// "tcp", "tcp4", "tcp6"
// "udp", "udp4", "udp6":
// "ip", "ip4", "ip6":
func TelnetPort(protocol string, ip string, port int, timeout int) error {
	if !IsIp(ip) {
		return fmt.Errorf("IP地址不正确,ip=%s", ip)
	}

	// 有效端口范围为 1-65535。
	if port < 1 || port > 65535 {
		return fmt.Errorf("端口不正确,port=%d", port)
	}

	// JoinHostPort 统一处理 IPv4/IPv6 的方括号，替代硬编码 "[%s]:%d"。
	addr := net.JoinHostPort(ip, strconv.Itoa(port))
	con, err := net.DialTimeout(protocol, addr, time.Duration(timeout)*time.Second)
	if err != nil {
		// 保留原始错误，便于排查连接失败原因。
		return fmt.Errorf("%s(%s)端口不通: %w", addr, protocol, err)
	}
	_ = con.Close()

	return nil
}
