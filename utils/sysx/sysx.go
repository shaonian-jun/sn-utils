// Package sysx 提供设备标识、MAC 地址与运行环境探测工具。
package sysx

import (
	"encoding/json"
	"runtime"
	"strings"

	"github.com/shaonian-jun/sn-utils/utils/commandx"
	"github.com/shaonian-jun/sn-utils/utils/constant"
	"github.com/shaonian-jun/sn-utils/utils/netx"
	"github.com/shaonian-jun/sn-utils/utils/stringx"
	"github.com/sirupsen/logrus"
)

// GetDeviceUuid 获取设备标识，将主板号或者主板序列号作为设备标识
func GetDeviceUuid() string {
	var deviceUuid string
	output, _ := commandx.Exec(constant.DmidecodeSystemUuid)
	systemUuid := strings.TrimSpace(string(output))
	deviceUuid = systemUuid
	//兜底一下
	if stringx.IsEmpty(deviceUuid) {
		output, _ = commandx.Exec(constant.CatBootId)
		deviceUuid = strings.TrimSpace(string(output))
	}
	return deviceUuid
}

// GetDeviceSerialNumber 获取设备的序列号。
// 该函数首先尝试通过系统命令获取设备的序列号。
// 如果序列号不可用或为空，则尝试获取系统UUID作为替代。
// 如果系统UUID也不可用，则作为最后的备用方案，尝试获取boot id。
// 这个函数返回设备的序列号、系统UUID或boot id，具体取决于哪些信息可用。
func GetDeviceSerialNumber() string {
	var serialNum string
	// 尝试获取系统序列号
	output, _ := commandx.Exec(constant.DmidecodeSystemSerialNumber)
	serialNum = strings.TrimSpace(string(output))
	// 如果序列号有效且不是“不可用”，则使用该序列号
	if !stringx.IsEmpty(serialNum) && serialNum != "N/A" {
		return serialNum
	} else {
		// 如果序列号不可用，尝试获取系统UUID
		return GetDeviceUuid()
	}
}

// GetMacSN 获取本机MAC地址的哈希值作为唯一的序列号
// 此函数首先调用addr_util.GetLocalMac()获取本机的MAC地址数组，
// 然后使用json.Marshal将MAC地址数组转换为JSON格式的字节切片，
// 返回计算得到的哈希值字符串。
func GetMacSN() []byte {
	// 获取本机MAC地址数组
	macArr := netx.GetLocalMac()
	// 将MAC地址数组转换为JSON格式的字节切片
	macBytes, _ := json.Marshal(macArr)
	// 返回计算得到的哈希值字符串
	return macBytes
}

// IsWindows 判断当前操作系统是否为Windows。
// 该函数通过比较环境变量与运行时操作系统标识来确定操作系统。
// 如果操作系统为Windows，则返回true；否则返回false。
func IsWindows() bool {
	// 检查当前运行时操作系统标识是否与Windows环境变量标识相同。
	if "windows" == runtime.GOOS {
		// 如果相同，则表明当前操作系统为Windows，返回true。
		return true
	}
	// 如果不相同，则表明当前操作系统不是Windows，返回false。
	return false
}

// IsVMware 检查运行环境是否为 VMware
// 该函数通过执行系统命令获取系统制造商信息，并判断是否包含 "vmware"
// 返回值: bool 类型，如果系统制造商为 VMware，则返回 true，否则返回 false
func IsVMware() bool {
	output, err := commandx.Exec(constant.ManufacturerName)
	// 如果执行命令出错或者没有返回信息，则认为不是 VMware，返回 false
	if err != nil {
		return false
	}
	// 将命令输出结果去除前后空格
	nameStr := strings.TrimSpace(string(output))
	// 判断制造商信息中是否包含 "vmware"，不区分大小写
	// 如果包含 "vmware"，则认为系统运行在 VMware 虚拟化平台上，返回 true
	result := strings.Contains(strings.ToLower(nameStr), "vmware")
	logrus.Infof("Server Run Env IsVMware: [%v]", result)
	return result
}
