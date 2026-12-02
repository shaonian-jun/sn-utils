package netx

import (
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"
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

// IsPortInUse 判断本机 TCP 端口是否已被占用。
// 非法端口返回 false；任一探测地址无法监听时返回 true（含权限不足等非占用原因）。
// Windows 上 ":port" 只对应 IPv6 通配地址，无法发现绑定在 127.0.0.1 的端口，
// 因此同时探测 IPv4 通配、IPv4 回环与 IPv6 通配三个地址。
func IsPortInUse(port int) bool {
	if port < 1 || port > 65535 {
		logrus.Warnf("IsPortInUse: 非法端口 %d", port)
		return false
	}
	p := strconv.Itoa(port)
	addresses := []string{
		net.JoinHostPort("0.0.0.0", p),
		net.JoinHostPort("127.0.0.1", p),
		net.JoinHostPort("::", p),
	}
	for _, addr := range addresses {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			// 端口占用属于预期结果，改用 Debug 级别避免污染错误日志。
			logrus.Debugf("IsPortInUse: %s 无法监听: %v", addr, err)
			return true
		}
		_ = ln.Close()
	}
	return false
}
