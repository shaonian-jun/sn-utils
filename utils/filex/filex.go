// Package filex 提供文件读写、目录操作、ZIP 压缩解压（含路径穿越防护）与文件名校验。
package filex

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/shaonian-jun/sn-utils/utils/constant"
	"github.com/shaonian-jun/sn-utils/utils/datex"
	"github.com/sirupsen/logrus"
)

// 预编译正则，避免每次调用重复编译。
var validFileNameRe = regexp.MustCompile(`^[a-zA-Z0-9\-_.（） ()]+$`)

// hasParentDirSegment 判断路径中是否存在单独的 ".." 段。
// 原实现用 strings.Contains(path, "..")，会把 "a..b" 这类合法名称误判为路径穿越。
func hasParentDirSegment(p string) bool {
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return true
		}
	}
	return false
}

// isWindowsDrivePath 识别 "C:/foo"、"C:\foo" 形式的盘符路径（在非 Windows 平台上也能拦截）。
func isWindowsDrivePath(p string) bool {
	if len(p) < 2 || p[1] != ':' {
		return false
	}
	c := p[0]
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// PathExists
// 判断文件或文件夹是否存在
// 如果返回的错误为nil,说明文件或文件夹存在
// 如果返回的错误类型使用os.IsNotExist()判断为true,说明文件或文件夹不存在
// 如果返回的错误为其它类型,则不确定是否在存在/*
func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// SafeJoinUnderBase 将相对路径拼到 base 下，并确保 Clean 后仍落在 base 目录内（防路径穿越）。
// rel 不允许包含 .. 段、绝对路径或盘符。
func SafeJoinUnderBase(base, rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", errors.New("empty path")
	}
	// 统一分隔符，保证 "a\b" 在各平台都被当作子目录而非文件名。
	rel = strings.ReplaceAll(rel, `\`, "/")
	// Windows 的 filepath.IsAbs 不认前导 "/"，需额外判断，否则 "/etc/passwd"
	// 会被当成相对路径放行。
	if filepath.IsAbs(rel) || strings.HasPrefix(rel, "/") || isWindowsDrivePath(rel) || hasParentDirSegment(rel) {
		return "", errors.New("invalid path")
	}

	baseClean := filepath.Clean(base)
	full := filepath.Clean(filepath.Join(baseClean, filepath.FromSlash(rel)))
	// 用 filepath.Rel 判断逃逸：原前缀判断在 base 为 "." 时会把所有条目都误拒。
	sep := string(filepath.Separator)
	relPath, err := filepath.Rel(baseClean, full)
	if err != nil || relPath == ".." || strings.HasPrefix(relPath, ".."+sep) || filepath.IsAbs(relPath) {
		return "", errors.New("path escapes base")
	}
	return full, nil
}

// SafeTmpSubPath 校验 tmp 子目录 ID（仅字母数字与 _-），并返回 base/id[/fileName] 的安全绝对路径。
func SafeTmpSubPath(tmpDir, dstpathID, fileName string) (dirPath, filePath string, err error) {
	dstpathID = strings.TrimSpace(dstpathID)
	if dstpathID == "" {
		return "", "", errors.New("empty dstpathID")
	}
	for _, r := range dstpathID {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-'
		if !ok {
			return "", "", errors.New("invalid dstpathID")
		}
	}
	dirPath, err = SafeJoinUnderBase(tmpDir, dstpathID)
	if err != nil {
		return "", "", err
	}
	if fileName == "" {
		return dirPath, "", nil
	}
	// 只拒绝真正的上级目录与路径分隔符，"a..b" 是合法文件名。
	if hasParentDirSegment(fileName) || strings.ContainsAny(fileName, `/\`) {
		return "", "", errors.New("invalid fileName")
	}
	filePath, err = SafeJoinUnderBase(dirPath, fileName)
	if err != nil {
		return "", "", err
	}
	return dirPath, filePath, nil
}

// ReadFileBytes 原实现在检查 err 之前就 defer fileObj.Close()，
// 打开失败时 fileObj 为 nil，会触发空指针解引用。
func ReadFileBytes(path string) ([]byte, error) {
	fileObj, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer fileObj.Close()
	return io.ReadAll(fileObj)
}

// GetBetweenStr 从 start 之后查找 end；原实现在整串中查找 end，
// 当 end 出现在 start 之前时会因切片下界大于上界而 panic。
func GetBetweenStr(str, start, end string) string {
	n := strings.Index(str, start)
	if n == -1 {
		return ""
	}
	rest := str[n+len(start):]
	m := strings.Index(rest, end)
	if m == -1 {
		return ""
	}
	return rest[:m]
}

// WriteToFile 以截断模式创建文件并写入数据，返回写入或 Flush 阶段的错误。
func WriteToFile(filePath string, outPut []byte) error {
	f, err := os.Create(filepath.Clean(filePath))
	if err != nil {
		return err
	}
	defer f.Close()
	writer := bufio.NewWriter(f)
	if _, err = writer.Write(outPut); err != nil {
		return err
	}
	// Flush 的错误必须返回，否则缓冲区内容可能根本没落盘。
	return writer.Flush()
}

// Write2File 以 0666 权限打开（必要时创建）并截断写入数据。
func Write2File(filePath string, outPut []byte) error {
	f, err := os.OpenFile(filepath.Clean(filePath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, constant.SharedData)
	if err != nil {
		return err
	}
	defer f.Close()
	writer := bufio.NewWriter(f)
	if _, err = writer.Write(outPut); err != nil {
		return err
	}
	return writer.Flush()
}

// 解压炸弹防护：单文件 / 总解压大小 / 条目数上限（UncompressedSize64 可伪造，实际写入仍靠 LimitReader）
const (
	// maxZipEntryCount 限制单个压缩包的条目总数，防止解压炸弹。
	maxZipEntryCount = 10000
	maxZipFileSize   = 100 * 1024 * 1024 // 单文件最大 100MB
	maxZipTotalSize  = 500 * 1024 * 1024 // 累计最大 500MB
)

// DeCompress zip解压
func DeCompress(zipFile string, destDir string) error {
	zipReader, err := zip.OpenReader(zipFile)
	if err != nil {
		return errors.WithMessage(err, "ZIP解压失败，读取压缩文件错误")
	}
	defer zipReader.Close()

	if len(zipReader.File) > maxZipEntryCount {
		return errors.New("ZIP解压失败，压缩包内文件数量超过限制")
	}

	destDirClean := filepath.Clean(destDir)
	var totalUncompressed uint64

	for _, f := range zipReader.File {
		filePath := filepath.Join(destDirClean, f.Name)
		// 防止 Zip Slip：用 filepath.Rel 判断相对路径是否逃逸，
		// 兼容 destDir 为 "." 等情形（原前缀判断会误拒绝全部条目）。
		rel, err := filepath.Rel(destDirClean, filepath.Clean(filePath))
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
			return errors.New("ZIP解压失败，压缩包内存在非法路径")
		}

		if f.FileInfo().IsDir() {
			if err = os.MkdirAll(filePath, constant.PermPublicEntry); err != nil {
				return errors.WithMessage(err, "ZIP解压失败，创建目录失败")
			}
			continue
		}

		// 符号链接条目的链接目标不受上述路径校验约束，直接拒绝。
		if f.Mode()&os.ModeSymlink != 0 {
			return errors.New("ZIP解压失败，压缩包内存在符号链接")
		}

		if f.UncompressedSize64 > maxZipFileSize {
			return errors.New("ZIP解压失败，压缩包内单文件超过大小限制")
		}
		totalUncompressed += f.UncompressedSize64
		if totalUncompressed > maxZipTotalSize {
			return errors.New("ZIP解压失败，解压后总大小超过限制")
		}

		if exist, _ := PathExists(filepath.Dir(filePath)); !exist {
			if err = os.MkdirAll(filepath.Dir(filePath), constant.PermPublicEntry); err != nil {
				return err
			}
		}

		inFile, err := f.Open()
		if err != nil {
			return errors.WithMessage(err, "ZIP解压失败，打开zip包内文件失败")
		}

		// zip 条目可能未携带权限位（mode 为 0），此时应使用默认文件权限，
		// 否则会创建出权限为 000 的文件。
		mode := f.Mode().Perm()
		if mode == 0 {
			mode = constant.PermPublicFile
		}
		outFile, err := os.OpenFile(filepath.Clean(filePath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
		if err != nil {
			inFile.Close()
			return err
		}

		// +1：多读到 1 字节即可判定超限，避免仅依赖可伪造的 UncompressedSize64
		written, err := io.Copy(outFile, io.LimitReader(inFile, maxZipFileSize+1))
		outFile.Close()
		inFile.Close()
		if err != nil {
			return errors.WithMessage(err, "ZIP解压失败，解压过程数据写入失败")
		}
		if written > maxZipFileSize {
			return errors.New("ZIP解压失败，压缩包内单文件超过大小限制")
		}
	}
	return nil
}

// compress 以空排除列表与 isRoot=true 调用 compressExInclude，
// 提供不排除任何子目录的默认 zip 压缩行为。
func compress(file *os.File, prefix string, zw *zip.Writer) error {
	return compressExInclude(file, prefix, zw, nil, true)
}

// 打压缩包，不包含第一层文件夹目录
func compressExInclude(file *os.File, prefix string, zw *zip.Writer, folders []string, isRoot bool) error {
	if prefix != "" {
		prefix = prefix + "/"
	}
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.IsDir() {
		// 过滤掉排除的文件夹
		for _, folderName := range folders {
			if strings.HasSuffix(info.Name(), folderName) || strings.Contains(info.Name(), ".log") || strings.HasPrefix(info.Name(), folderName) {
				return nil
			}
		}
		if !isRoot {
			prefix = prefix + info.Name()
		}
		fileInfos, err := file.Readdir(-1)
		if err != nil {
			return err
		}
		// 增加对空目录的判断
		if len(fileInfos) <= 0 {
			header, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}
			header.Name = prefix
			if _, err = zw.CreateHeader(header); err != nil {
				return err
			}
			file.Close()
		}

		for _, fi := range fileInfos {
			f, err := os.Open(filepath.Join(file.Name(), fi.Name()))
			if err != nil {
				return err
			}
			// 原实现在循环内 defer f.Close()，会一直累积到函数返回。
			err = compressExInclude(f, prefix, zw, folders, false)
			_ = f.Close()
			if err != nil {
				return err
			}
		}
	} else {
		for _, folderName := range folders {
			if strings.HasSuffix(info.Name(), folderName) || strings.Contains(info.Name(), ".log") || strings.HasPrefix(info.Name(), folderName) {
				return nil
			}
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = prefix + header.Name
		writer, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		_, err = io.Copy(writer, file)
		file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// DelDir 递归删除目录及其内容。
func DelDir(path string) error {
	err := os.RemoveAll(path)

	if err != nil {
		return err
	}
	return nil
}

// DelFile 删除单个文件。
func DelFile(path string) error {
	err := os.Remove(path)
	if err != nil {
		return err
	}
	return nil
}

// MvFile 重命名或移动文件；跨分区时需调用方自行处理。
func MvFile(sourcePath, destinationPath string) error {
	err := os.Rename(sourcePath, destinationPath)
	if err != nil {
		return err
	}
	return nil
}

// DirGet 目录不存在则创建，
func DirGet(dirPath string) string {
	//判断目录是否存在
	exists, _ := PathExists(dirPath)
	if !exists {
		err := os.MkdirAll(dirPath, 0755)
		if err != nil {
			logrus.Errorf("-----mkdir [%s]目录err:%v\n", dirPath, err)
		}
	}
	return dirPath
}

// ReadJsonFileToMap 读取json格式文件转map
func ReadJsonFileToMap(jsonpath string) (map[string]interface{}, error) {
	f, err := os.Open(filepath.Clean(jsonpath))
	if err != nil {
		fmt.Println("open file err = ", err)
		return nil, err
	}
	defer f.Close()
	mapInfo := make(map[string]interface{})
	decoder := json.NewDecoder(f)
	err = decoder.Decode(&mapInfo)
	if err != nil {
		fmt.Printf("json decode has error:%v\n", err)
		return mapInfo, err
	}
	return mapInfo, nil
}

// 判断所给路径是否为文件夹
func IsDir(path string) bool {
	s, err := os.Stat(path)
	if err != nil {
		return false
	}
	return s.IsDir()
}

// AppendDirSeparator 确保目录路径以 / 结尾；空字符串原样返回。
func AppendDirSeparator(dir string) string {
	if len(dir) > 0 {
		lastStr := dir[len(dir)-1:]
		if lastStr != "/" {
			return dir + "/"
		} else {
			return dir
		}
	}
	return dir
}

// LimitFileCheck 文件大小校验的返回码。
// 原实现借用 math.MinInt8 / math.MaxInt8 充当状态码，语义不明。
const (
	// FileCheckOK 表示文件大小校验通过。
	FileCheckOK = 0
	// FileCheckInvalidLimit 表示上限参数无法解析。
	FileCheckInvalidLimit = -1
	// FileCheckExceedLimit 表示文件超过配置的大小上限。
	FileCheckExceedLimit = 1
)

// LimitFileCheck 文件大小校验
func LimitFileCheck(dstFileTmpPath, maxSizeInt string) (int, error) {
	stat, err := os.Stat(dstFileTmpPath)
	if err != nil {
		return FileCheckOK, err
	}

	size := stat.Size()
	calFileSize := size / 1048576
	//文件大小限制可以从字典表中获取
	maxSize, err := strconv.ParseInt(maxSizeInt, 10, 64)
	if err != nil {
		logrus.Errorf("解析文件最大值 to int64 error：[%v]\n", err)
		return FileCheckInvalidLimit, err
	}
	calFileSizeStr := strconv.FormatInt(calFileSize, 10)
	if calFileSize > maxSize {
		logrus.Errorf("上传文件大小为：[%d]\n", calFileSize)
		maxSizeStr := strconv.FormatInt(maxSize, 10)
		return FileCheckExceedLimit, errors.New("上传文件为" + calFileSizeStr + "MB,已超过系统设置的最大值，文件最大值为" + maxSizeStr + "MB")
	}
	return FileCheckOK, nil
}

// IsZipFile reports file whether is a zip file.
// 用 io.ReadFull 代替单次 Read，避免短读导致零填充误判。
func IsZipFile(filePath string) (bool, error) {
	f, err := os.Open(filepath.Clean(filePath))
	if err != nil {
		return false, err
	}
	defer f.Close()

	buf := make([]byte, 4)
	n, err := io.ReadFull(f, buf)
	if err == io.EOF || errors.Is(err, io.ErrUnexpectedEOF) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return n == 4 && bytes.Equal(buf, []byte("PK\x03\x04")), nil
}

// IsTarArchive 判断文件是否为 tar / tar.gz / tar.xz 格式
func IsTarArchive(filePath string) (bool, error) {
	f, err := os.Open(filepath.Clean(filePath))
	if err != nil {
		return false, err
	}
	defer f.Close()

	// 读取前6字节
	buf := make([]byte, 6)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, err
	}
	// 实际读到的字节少于6，截断对比
	if n < 6 {
		buf = buf[:n]
	}

	// 1. tar.xz 魔数 6 字节
	xzMagic := []byte{0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00}
	if bytes.Equal(buf, xzMagic) {
		return true, nil
	}

	// 2. tar.gz (gzip) 魔数 2 字节
	if len(buf) >= 2 && buf[0] == 0x1F && buf[1] == 0x8B {
		return true, nil
	}

	// 3. 重置文件指针，判断原生 tar
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return false, err
	}

	tarBuf := make([]byte, 262)
	tarN, err := io.ReadFull(f, tarBuf)
	if err != nil && err != io.EOF && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, err
	}
	// tar 头至少 262 字节，不足时不应拿零填充区去比较 magic。
	if tarN < 262 {
		return false, nil
	}

	// 标准 ustar tar 标识
	if bytes.Equal(tarBuf[257:262], []byte("ustar")) {
		return true, nil
	}

	return false, nil
}

// FormatFileSize 字节的单位转换 保留两位小数
func FormatFileSize(fileSize int64) (size string) {
	if fileSize < 1024 {
		return fmt.Sprintf("%.2fB", float64(fileSize)/float64(1))
	} else if fileSize < (1024 * 1024) {
		return fmt.Sprintf("%.2fKB", float64(fileSize)/float64(1024))
	} else if fileSize < (1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fMB", float64(fileSize)/float64(1024*1024))
	} else if fileSize < (1024 * 1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fGB", float64(fileSize)/float64(1024*1024*1024))
	} else if fileSize < (1024 * 1024 * 1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fTB", float64(fileSize)/float64(1024*1024*1024*1024))
	} else { //if fileSize < (1024 * 1024 * 1024 * 1024 * 1024 * 1024)
		return fmt.Sprintf("%.2fPB", float64(fileSize)/float64(1024*1024*1024*1024*1024))
	}
}

// IsValidFileName 判断文件名是否合法
// 文件名只允许英文字符、数字和 - _;后缀名和输入的参数保持一致
// fileName文件名 fileExt 文件后缀名
func IsValidFileName(fileName, fileExt string) error {
	// 1. 检查后缀名
	if !strings.HasSuffix(fileName, fileExt) {
		logrus.Errorf("file_util>>>>>> invalid file extension: [%s]", fileName)
		return errors.New("不支持的文件后缀")
	}

	// 2. 检查文件名（去掉后缀）是否仅由英文、数字和 '-' '_' '.' 组成
	baseName := strings.TrimSuffix(fileName, fileExt)
	if !validFileNameRe.MatchString(baseName) {
		logrus.Errorf("file_util>>>>>> fileName contains invalid characters (only English, digits , '-' and '_' allowed): [%s]", fileName)
		return errors.New("文件名格式错误")
	}
	return nil
}

// IsNonRootPath 判断路径不为空 不为根目录 不能跳转到上级目录
func IsNonRootPath(path string) bool {
	if path == "" {
		return false
	}
	if filepath.Clean(path) == string(filepath.Separator) {
		return false
	}
	return !hasParentDirSegment(path)
}

// TimeAndRandName 生成「时间戳 + 4 位随机数」形式的文件名前缀。
// 原实现只返回时间戳、不含任何随机部分，同一毫秒内多次调用会重名；
// 此处补齐随机后缀，使函数名与行为一致。
func TimeAndRandName() string {
	return fmt.Sprintf("%s_%04d",
		datex.FormatWithTemp(time.Now(), datex.TimeTemplate_YYYYMMDDHHmmSSsss),
		rand.Intn(10000))
}

// ReadFileFromCtx 读取请求中的文件内容
func ReadFileFromCtx(ctx *gin.Context, dstFileTmpPath string) ([]byte, error) {
	ctx.Header("Content-Type", "text/plain;charset=utf-8")

	//获取升级包数据文件
	packName, err := ctx.FormFile("packName")
	if err != nil {
		logrus.Errorf("ReadFileFromCtx error %s", err.Error())
		return nil, err
	}
	if err = CheckUploadFileName(packName); err != nil {
		return nil, err
	}
	//解决tmp目录被SaveUploadedFile方法改成750权限问题，2026年12月30日10:57:58
	if strings.HasPrefix(dstFileTmpPath, "/tmp") {
		var mode os.FileMode = 0o1777
		if err = ctx.SaveUploadedFile(packName, dstFileTmpPath, mode); err != nil {
			logrus.Errorf("ReadFileFromCtx to save error %s", err.Error())
			return nil, err
		}
	} else {
		if err = ctx.SaveUploadedFile(packName, dstFileTmpPath); err != nil {
			logrus.Errorf("ReadFileFromCtx to save error %s", err.Error())
			return nil, err
		}
	}

	fileBytes, err := ReadFileBytes(dstFileTmpPath)
	if err != nil {
		logrus.Errorf("ReadFileBytes error,error:[%v]\n", err)
		return nil, err
	}
	return fileBytes, nil
}

// CheckUploadFileName 校验上传文件头中的 Filename（路径穿越）
func CheckUploadFileName(fh *multipart.FileHeader) error {
	if fh == nil {
		return errors.New("文件不能为空")
	}
	return CheckNoPathTraversal(fh.Filename)
}

// CheckNoPathTraversal 拒绝含 ../、./、/、\ 等路径穿越字符的文件名
func CheckNoPathTraversal(fileName string) error {
	name := strings.TrimSpace(fileName)
	if name == "" {
		return errors.New("文件名不能为空")
	}
	if name == "." || name == ".." ||
		strings.Contains(name, "..") || strings.Contains(name, "./") || strings.ContainsAny(name, `/\`) {
		logrus.Errorf("file_util>>>>>> path traversal in fileName: [%s]", fileName)
		return errors.New("文件名包含非法路径字符")
	}
	return nil
}
