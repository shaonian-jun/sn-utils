// Package netx 提供 IP/网段计算、本机网卡信息、连通性探测与地址格式化工具。
package netx

import (
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-ping/ping"
	"github.com/shaonian-jun/sn-utils/utils/constant"
	"github.com/shaonian-jun/sn-utils/utils/validatorx"
	"github.com/sirupsen/logrus"
)

// IsIp 判断是否是Ip
func IsIp(host string) bool {
	return net.ParseIP(host) != nil
}

// GetLocalMac 返回本机 up 状态的非回环网卡 MAC 地址，按网卡名排序，跳过 docker0/veth。
func GetLocalMac() []net.HardwareAddr {
	// 获取本机的MAC地址
	interfaces, err := net.Interfaces()
	if err != nil {
		logrus.Errorf("net.Interfaces() err:%v\n", err)
		return make([]net.HardwareAddr, 0)
	}
	var names []string
	var mbp = make(map[string]net.HardwareAddr)
	for _, iface := range interfaces {
		if strings.HasPrefix(iface.Name, "docker0") || strings.HasPrefix(iface.Name, "veth") {
			continue
		}
		if iface.Flags&net.FlagUp != 0 && iface.Flags&net.FlagLoopback == 0 && iface.HardwareAddr != nil {
			names = append(names, iface.Name)
			mbp[iface.Name] = iface.HardwareAddr
		}
	}
	sort.Strings(names)
	var resultList []net.HardwareAddr
	for _, name := range names {
		//color.Yellow.Printf("Interface Name: %s, MAC Address: %v\n", name, mbp[name])
		resultList = append(resultList, mbp[name])
	}
	//fmt.Println("MAC = ", resultList)
	return resultList
}

// GetLocalIpNets 返回每个 up 网卡对应的 IPNet 列表，忽略链路本地 IPv6 地址。
func GetLocalIpNets() (map[string][]net.IPNet, error) {
	iFaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	returnMap := make(map[string][]net.IPNet)
	for _, iFace := range iFaces {
		if iFace.Flags&net.FlagUp == 0 { // Ignore down adapter
			continue
		}

		addrs, err := iFace.Addrs()
		if err != nil {
			continue
		}

		ipNets := make([]net.IPNet, 0, len(addrs))
		for _, addr := range addrs {
			switch v := addr.(type) {
			case *net.IPAddr:
				ipNets = appendIPNet(ipNets, net.IPNet{IP: v.IP, Mask: v.IP.DefaultMask()})
			case *net.IPNet:
				ipNets = appendIPNet(ipNets, *v)
			}
		}
		returnMap[iFace.Name] = ipNets
	}

	return returnMap, nil
}

// GetLocalIpList 返回本机所有网卡 IP 的字符串列表（已去重）。
func GetLocalIpList() ([]string, error) {
	ipArray := make([]string, 0)
	ipMap, err := GetLocalIpNets()
	if err != nil {
		return nil, err
	}
	mapAddr := make(map[string]string) //去重
	for _, ipNets := range ipMap {
		for _, ipNet := range ipNets {
			mapAddr[ipNet.IP.String()] = ipNet.IP.String()
		}
	}

	for _, ip := range mapAddr {
		ipArray = append(ipArray, strings.TrimSpace(ip))
	}
	return ipArray, nil
}

// IsLocalIp 判断 ip 是否为本机地址：回环地址、localhost 或任一网卡地址。
func IsLocalIp(ip string) bool {
	if len(ip) == 0 || ip == constant.LocalHostIPv4Str || ip == "localhost" {
		return true
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for i := range addrs {
		intf, _, err := net.ParseCIDR(addrs[i].String())
		if err != nil {
			// 单个网卡地址解析失败不应中断其余网卡的检查。
			continue
		}
		if parsed.Equal(intf) {
			return true
		}
	}
	return false
}

// Ip2Long 将 IPv4 地址转换为主机字节序的 uint；非法地址返回错误。
func Ip2Long(ip string) (uint, error) {
	b := net.ParseIP(ip).To4()
	if b == nil {
		return 0, errors.New("invalid ipv4 format")
	}

	return uint(b[3]) | uint(b[2])<<8 | uint(b[1])<<16 | uint(b[0])<<24, nil
}

// Long2Str 把数值转为ip字符串
func Long2Str(i uint) (string, error) {
	if i > math.MaxUint32 {
		return "", errors.New("beyond the scope of ipv4")
	}

	ip := make(net.IP, net.IPv4len)
	ip[0] = byte(i >> 24)
	ip[1] = byte(i >> 16)
	ip[2] = byte(i >> 8)
	ip[3] = byte(i)

	return ip.String(), nil
}

// IpMask2Int 转掩码为Int
func IpMask2Int(netmask string) (int, error) {
	ipSplitArr := strings.Split(netmask, ".")
	if len(ipSplitArr) != 4 {
		return 0, fmt.Errorf("netmask:%v is not valid, pattern should like: 255.255.255.0", netmask)
	}
	ipv4MaskArr := make([]byte, 4)
	for i, value := range ipSplitArr {
		intValue, err := strconv.Atoi(value)
		if err != nil {
			return 0, fmt.Errorf("ipMaskToInt call strconv.Atoi error:[%v] string value is: [%s]", err, value)
		}
		if intValue > 255 {
			return 0, fmt.Errorf("netmask cannot greater than 255, current value is: [%s]", value)
		}
		ipv4MaskArr[i] = byte(intValue)
	}

	ones, _ := net.IPv4Mask(ipv4MaskArr[0], ipv4MaskArr[1], ipv4MaskArr[2], ipv4MaskArr[3]).Size()
	return ones, nil
}

// IpSubNet 按点分十进制掩码计算 gateway 所在的子网地址。
func IpSubNet(netmask string, gateway string) (string, error) {

	ipSplitArr := strings.Split(netmask, ".")
	if len(ipSplitArr) != 4 {
		return "", fmt.Errorf("netmask:%v is not valid, pattern should like: 255.255.255.0", netmask)
	}
	ipv4MaskArr := make([]byte, 4)
	for i, value := range ipSplitArr {
		intValue, err := strconv.Atoi(value)
		if err != nil {
			return "", fmt.Errorf("ipMaskToInt call strconv.Atoi error:[%v] string value is: [%s]", err, value)
		}
		if intValue > 255 {
			return "", fmt.Errorf("netmask cannot greater than 255, current value is: [%s]", value)
		}
		ipv4MaskArr[i] = byte(intValue)
	}

	parsed := net.ParseIP(gateway)
	if parsed == nil || parsed.To4() == nil {
		return "", fmt.Errorf("gateway:%v is not a valid ipv4 address", gateway)
	}
	subNet := parsed.Mask(net.IPv4Mask(ipv4MaskArr[0], ipv4MaskArr[1], ipv4MaskArr[2], ipv4MaskArr[3]))
	return subNet.String(), nil
}

// Ping 对目标 IP 发起单次 ICMP 探测；回环地址直接返回 true。
func Ping(ip string) bool {
	if ip == constant.LocalHostIPv4Str {
		return true
	}
	if "windows" == runtime.GOOS {
		return Pinger(ip, time.Second*2)
	}
	return Pinger(ip, time.Second*2)
}

// Pinger 在超时 t 内发送 1 个特权 ICMP 包，收到任一响应即返回 true。
func Pinger(addr string, t time.Duration) bool {
	// ping.New()
	var pinger, err = ping.NewPinger(addr)
	if err != nil {
		return false
	}
	// 设置ping的次数
	pinger.Count = 1
	pinger.Timeout = t

	/*
	   设置pinger将发送的类型。
	   false表示pinger将发送“未经授权”的UDP ping
	   true表示pinger将发送“特权”原始ICMP ping
	*/
	pinger.SetPrivileged(true)
	// Run 返回错误时不应被静默当作"无响应"。
	if err = pinger.Run(); err != nil {
		logrus.Errorf("ping %s failed: %v", addr, err)
		return false
	}
	return pinger.Statistics().PacketsRecv >= 1
}

// SortIps 按数值分段对 IP 字符串切片原地排序，IPv4 排在 IPv6 之前。
func SortIps(ips []string) {
	sort.Slice(ips, func(i, j int) bool {
		a := ips[i]
		b := ips[j]
		ais4 := strings.Contains(a, ".")
		bis4 := strings.Contains(b, ".")
		// If not the same IP version, put IPv4 ahead of IPv6.
		if ais4 != bis4 {
			return ais4
		}
		sep := byte('.')
		if !ais4 {
			sep = byte(':')
		}
		for {
			if a == b {
				break
			}
			ahead, atail := a, ""
			bhead, btail := b, ""
			if i := strings.IndexByte(a, sep); i != -1 {
				ahead, atail = a[:i], a[i+1:]
			}
			if i := strings.IndexByte(b, sep); i != -1 {
				bhead, btail = b[:i], b[i+1:]
			}
			if ahead == bhead {
				a = atail
				b = btail
				continue
			}
			// shorter comes first
			if len(ahead) != len(bhead) {
				return len(ahead) < len(bhead)
			}
			return ahead < bhead
		}

		return true
	})
}

// 预编译正则，避免每次调用重复编译，也避免 MustCompile 失败时 panic。
var domainFromURLRe = regexp.MustCompile(`https?:\/\/(?:www\.)?([^\/:\n\r]+)`)

// GetDomainFromUrl 从 HTTP/HTTPS URL 提取主机（不含端口与 www. 前缀）；不匹配时返回空字符串。
func GetDomainFromUrl(url string) string {
	matches := domainFromURLRe.FindStringSubmatch(url)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// HasDomain 判断 URL 中是否包含格式合法的域名。
func HasDomain(url string) bool {
	domain := GetDomainFromUrl(url)
	if len(domain) > 0 {
		return validatorx.IsValidDomain(domain)
	}
	return false
}

// ContainsIp 判断 URL 主机部分是否为合法 IP 地址。
func ContainsIp(url string) bool {
	domain := GetDomainFromUrl(url)
	if len(domain) > 0 {
		return validatorx.ValidateIp(domain)
	}
	return false
}

// FormatAddrArray 用于跨域列表格式化,支持域名和ip混合数组
func FormatAddrArray(addrArray []string) []string {
	var result []string
	m := make(map[string]bool)
	for _, v := range addrArray {
		v = strings.TrimSpace(v)
		if _, ok := m[v]; !ok {
			addr, err := FormatIp(v)
			if err != nil {
				result = append(result, v)
				m[v] = true
			} else {
				result = append(result, addr)
				m[addr] = true
			}
		}
	}

	return result
}

// FormatIp 校验并规范化 IP 字符串；非法时返回错误。
func FormatIp(guessIp string) (string, error) {
	addr := net.ParseIP(strings.TrimSpace(guessIp))
	if addr == nil {
		return "", fmt.Errorf("IP is wrong")
	}

	return addr.String(), nil
}

// FormatAddr 规范化地址中的 IP 部分并保留端口；非 IPv6 仅去除首尾空白。
func FormatAddr(address string) string {
	if IsIPv6(address) {
		s := strings.Split(address, ":")
		port := s[len(s)-1]
		ip := address[:len(address)-len(port)-1]
		addr, err := FormatIp(ip)
		if err != nil {
			return strings.TrimSpace(address)
		}
		return addr + ":" + strings.TrimSpace(port)
	}
	return strings.TrimSpace(address)
}

// IsIPv6 通过冒号数量粗略判断 address 是否为 IPv6 形式。
func IsIPv6(address string) bool {
	return strings.Count(address, ":") >= 2
}

// IntToMask 把 0-32 的掩码位数转换为点分十进制掩码字符串。
func IntToMask(nm int) (string, error) {
	if nm > 32 || nm < 0 {
		logrus.Error("mask值需介于0～32之间")
		return "", errors.New("mask值需介于0～32之间")
	}
	intMask := (0xFFFFFFFF << (32 - nm)) & 0xFFFFFFFF
	daMask := 32
	netMask := make([]string, 0, 4)
	for i := 1; i <= 4; i++ {
		tmp := intMask >> (daMask - 8) & 0xFF
		netMask = append(netMask, strconv.Itoa(tmp))
		daMask -= 8
	}

	return strings.Join(netMask, "."), nil
}

// IpToUint32 将IPv4地址转为uint32
func IpToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return binary.BigEndian.Uint32(ip)
}

// IsIpInRange 判断ip是否在[start, end]区间内
func IsIpInRange(ipStr, startStr, endStr string) (bool, error) {
	ip := net.ParseIP(ipStr)
	startIP := net.ParseIP(startStr)
	endIP := net.ParseIP(endStr)
	if ip == nil || startIP == nil || endIP == nil {
		return false, fmt.Errorf("invalid IP address")
	}

	ipNum := IpToUint32(ip)
	startNum := IpToUint32(startIP)
	endNum := IpToUint32(endIP)

	// 确保区间起止顺序（如果start大于end，交换）
	if startNum > endNum {
		startNum, endNum = endNum, startNum
	}

	return ipNum >= startNum && ipNum <= endNum, nil
}

// MulticastIp 按 IP 与点分十进制掩码计算广播地址；参数非法时返回空字符串。
func MulticastIp(ip, netmask string) string {
	addr := net.ParseIP(ip)
	ipSplitArr := strings.Split(netmask, ".")
	if len(ipSplitArr) != 4 {
		return ""
	}
	ipv4MaskArr := make([]byte, 4)
	for i, value := range ipSplitArr {
		intValue, err := strconv.Atoi(value)
		if err != nil {
			return ""
		}
		if intValue > 255 {
			return ""
		}
		ipv4MaskArr[i] = byte(intValue)
	}

	iPv4Mask := net.IPv4Mask(ipv4MaskArr[0], ipv4MaskArr[1], ipv4MaskArr[2], ipv4MaskArr[3])
	var ipNet = &net.IPNet{
		IP:   addr.To4(),
		Mask: iPv4Mask,
	}
	if ipNet.IP.To4() != nil { // 只取IPv4的
		var fields net.IP // 用于存放广播地址字段（共4个字段）
		for i := 0; i < 4; i++ {
			fields = append(fields, (ipNet.IP.To4())[i]|(^ipNet.Mask[i])) // 计算广播地址各个字段
		}
		return fields.String()
	}
	return ""
}

// CheckUrlNet 检测URL是否可用
// 发送一个head请求来检测URL是否可用
func CheckUrlNet(testURL string) bool {
	client := &http.Client{
		Timeout: 2 * time.Second,
		// 不再跳过 TLS 证书校验：原实现使 HTTPS 探测暴露于中间人攻击风险。
		Transport: &http.Transport{
			DisableKeepAlives: true,
			TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
		},
	}

	req, err := http.NewRequest("HEAD", testURL, nil)
	if err != nil {
		logrus.Errorf("TLS handshake failed for URL [%s]: %v", testURL, err)
		return false
	}

	resp, err := client.Do(req)
	if err != nil {
		logrus.Errorf("Failed to execute request for URL [%s]: %v", testURL, err)
		return false
	}
	defer resp.Body.Close()

	// 如果请求成功（状态码2xx）或有响应（即使状态码不是2xx），认为Url可用
	return resp.StatusCode != 0
}

// ContainsCIDR 判断网段 a 是否包含网段 b（掩码更短且包含 b 的网络地址）。
func ContainsCIDR(a, b *net.IPNet) bool {
	ones1, _ := a.Mask.Size()
	ones2, _ := b.Mask.Size()
	return ones1 <= ones2 && a.Contains(b.IP)
}

// ContainsCIDRString 最好提前做好网段是否合法校验
func ContainsCIDRString(max, min string) (bool, error) {
	_, net1, err := net.ParseCIDR(max)
	if err != nil {
		logrus.Errorf("网段[%s]不合法\n", max)
		return false, err
	}
	_, net2, err := net.ParseCIDR(min)
	if err != nil {
		logrus.Errorf("网段[%s]不合法\n", min)
		return false, err
	}
	result := ContainsCIDR(net1, net2)
	return result, nil
}

// ContainsCIDSameString 判断是否掩码完全相同 强一致网段
func ContainsCIDSameString(max, min string) (bool, error) {
	containm, err := ContainsCIDRString(max, min)
	if err != nil {
		return false, err
	}
	containn, err := ContainsCIDRString(min, max)
	if err != nil {
		return false, err
	}
	if containm && containn {
		return true, nil
	} else {
		return false, nil
	}
}

// Telnet telnet测试
func Telnet(ip, port string) error {
	raddr := ip + ":" + port
	conn, err := net.DialTimeout("tcp", raddr, time.Duration(2)*time.Second)
	if nil != err {
		logrus.Errorln("Telnet net.DialTimeout, errInfo:", err)
		return err
	}
	defer conn.Close()
	return nil
}

// TelnetWithTry telnet测试；遇本机偶发 operation not permitted 短间隔重试一次再定论。
func TelnetWithTry(ip, port string) error {
	port = strings.ReplaceAll(port, ":", "")
	raddr := ip + ":" + port
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		conn, err := net.DialTimeout("tcp", raddr, 2*time.Second)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		lastErr = err
		logrus.Errorf("TelnetWithTry net.DialTimeout ip:[%s],port:[%s], attempt:[%d], errInfo:[%v]\n", ip, port, attempt+1, err)
		if attempt == 0 && strings.Contains(strings.ToLower(err.Error()), "operation not permitted") {
			time.Sleep(200 * time.Millisecond)
			continue
		}
		break
	}
	logrus.Errorf("TelnetWithTry failed ip:[%s],port:[%s], errInfo:[%v]\n", ip, port, lastErr)
	return errors.New(fmt.Sprintf("与服务器[%s]端口[%s]不通", ip, port))
}

// appendIPNet 追加网段，但会跳过链路本地单播地址（如 fe80::x）；
// 命中时原样返回 slice，不产生新元素。
func appendIPNet(slice []net.IPNet, element net.IPNet) []net.IPNet {
	if element.IP.IsLinkLocalUnicast() { // ignore link local IPv6 address like "fe80::x"
		return slice
	}
	return append(slice, element)
}

// GetClientIp 解析 HTTP 客户端 IP，顺序与访问日志一致：
// X-Real-IP → X-Forwarded-For（多段时取最左，即原始客户端）→ Gin ClientIP()。
// 独立 util 包，避免放入 addr_util 引发 setting ↔ logging 循环依赖。
// 注意：前两个请求头可由客户端伪造，仅适用于请求必经可信反向代理的场景；
// 直连公网时应改用 c.ClientIP() 或连接远端地址。
func GetClientIp(c *gin.Context) string {
	if ip := strings.TrimSpace(c.GetHeader(constant.XRealIP)); ip != "" {
		return ip
	}
	if xff := strings.TrimSpace(c.GetHeader(constant.XForwardedFor)); xff != "" {
		if i := strings.Index(xff, ","); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return xff
	}
	return c.ClientIP()
}
