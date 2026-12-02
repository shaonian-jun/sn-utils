// Package xmlx 提供 XML 文件与字节流的序列化、反序列化及编码转换。
package xmlx

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shaonian-jun/sn-utils/utils/bytex"
	"github.com/shaonian-jun/sn-utils/utils/constant"
)

// ParseXML 将 XML 文件解析到调用方传入的指针。
// 原实现传入 &obj（*interface{}），解码结果不会写回调用方对象。
func ParseXML(xmlFilePath string, obj interface{}) (err error) {
	data, err := os.ReadFile(filepath.Clean(xmlFilePath))
	if err != nil {
		return fmt.Errorf("ParseXML->ReadFile %s error:%+v", xmlFilePath, err)
	}
	if obj == nil {
		return fmt.Errorf("ParseXML->Unmarshal error: obj must be a non-nil pointer")
	}
	if err = xml.Unmarshal(data, obj); err != nil {
		return fmt.Errorf("ParseXML->Unmarshal error:%+v", err)
	}
	return nil
}

// SaveXML 将对象序列化为带缩进的 XML，在内容前拼接 header 后写入文件。
func SaveXML(xmlFilePath string, obj interface{}, header string) (err error) {
	data, err := xml.MarshalIndent(obj, "", "    ")
	if err != nil {
		return fmt.Errorf("SaveXML->MarshalIndent error: %+v", err)
	}
	headerBytes := []byte(header)                 //加入XML头
	xmlOutPutData := append(headerBytes, data...) //拼接XML头和实际XML内容
	if err = os.WriteFile(xmlFilePath, xmlOutPutData, constant.PermGroupShare); err != nil {
		return fmt.Errorf("SaveXML->WriteFile(%s) error: %+v", xmlFilePath, err)
	}
	return nil
}

// SaveXmlObj 将对象序列化为 XML（自动添加 UTF-8 声明）并写入文件。
func SaveXmlObj(xmlObj interface{}, xmlPath string) error {
	updateXmlBytes, err := xml.MarshalIndent(xmlObj, "", "  ")
	if err != nil {
		return err
	}
	xmlHeader := "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
	xmlHeaderBytes := []byte(xmlHeader)
	if err = os.WriteFile(xmlPath, bytex.Combine(xmlHeaderBytes, updateXmlBytes), constant.PermGroupShare); err != nil {
		return err
	}
	return nil
}

// ReadXmlObjByBytes 将 XML 字节流解析到传入对象；声明为 GBK 时先转码为 UTF-8。
func ReadXmlObjByBytes(xmlFileBytes []byte, xmlObj interface{}) (err error) {
	xmlFileStr := string(xmlFileBytes)
	if strings.Contains(xmlFileStr, "encoding=\"GBK\"") {
		xmlFileBytes, err = bytex.GBK2UTF8(xmlFileBytes)
		if err != nil {
			return err
		}
		xmlFileStr = string(xmlFileBytes)
		xmlFileStr = strings.Replace(xmlFileStr, "encoding=\"GBK\"", "encoding=\"UTF-8\"", 1)
		xmlFileBytes = []byte(xmlFileStr)
	}
	// 解析XML
	err = xml.Unmarshal(xmlFileBytes, xmlObj)
	return err
}
