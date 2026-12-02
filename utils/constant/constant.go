// Package constant 存放项目级公共常量：文件权限、字段标识、正则与系统命令模板。
package constant

const (
	// SharedData rw-rw-rw-
	SharedData = 0666

	// PermPublicEntry 公共目录权限 drwxr-xr-x（原 0777 会让目录全局可写）。
	PermPublicEntry = 0755

	// PermPublicFile 公共文件权限 -rw-r--r--（原文件也用 0777，存在全局可写风险）。
	PermPublicFile = 0644

	// PermGroupShare 组内可读写，外部只读
	PermGroupShare = 0664
	// MoveFileCmd 移动文件的命令模板，两个占位符分别为源路径与目标路径。
	MoveFileCmd = `mv %s %s`
)

const (
	// Oid 脱敏数据类型：业务对象 ID。
	Oid = "oid"
	// Email 脱敏数据类型：邮箱地址。
	Email = "email"
	// Phone 脱敏数据类型：手机号。
	Phone = "phone"
	// SqlSensitive sql敏感关键字正则
	SqlSensitive = `(?i)(?:')|(?:--)|(\/\*.*?\*\/)|(\b(select|update|and|or|delete|insert|truncate|char|chr|into|substr|ascii|declare|exec|count|master|drop|execute)\b)`
)

const (
	// DmidecodeSystemUuid dmidecode获取系统uuid
	DmidecodeSystemUuid = `dmidecode -s system-uuid`

	// CatBootId cat boot_id文件内容
	CatBootId = `cat /proc/sys/kernel/random/boot_id`

	// DmidecodeSystemSerialNumber dmidecode获取系统序列号
	DmidecodeSystemSerialNumber = `dmidecode -s system-serial-number`

	// ManufacturerName 厂商名称
	ManufacturerName = `dmidecode -t system  | grep -E "Manufacturer|Product"`
)

const (
	// LocalHostIPv4Str 回环IPv4地址
	LocalHostIPv4Str = "127.0.0.1"
	// XRealIP X-Real-IP 头部获取真实 IP
	XRealIP = "X-Real-IP"

	// XForwardedFor X-Forwarded-For 头部
	XForwardedFor = "X-Forwarded-For"
)
