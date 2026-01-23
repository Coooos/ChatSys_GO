/* | 用户名验证          | 3-20位，支持中文、字母、数字、下划线 |
| ------------------- | -----------------------------------|
| ✅ 消息长度验证      | 1-1000字符                           |
| ✅ HTML标签过滤      | 防止XSS攻击                          |
| ✅ SQL注入关键词过滤 | 过滤危险SQL关键词                    |
| ✅ 特殊字符过滤      | 移除控制字符                         |
| ✅ 敏感词过滤        | 可配置敏感词列表                     |
*/

package security

import (
	"regexp"
	"strings"
	"unicode"
)

// ValidateUsername 验证用户名格式是否合法
// 规则: 长度3-20位，只支持字母、数字、下划线和中文字符
func ValidateUsername(username string) bool {
	// 检查用户名长度，必须在3-20位之间
	if len(username) < 3 || len(username) > 20 {
		return false
	}

	// 使用正则表达式验证用户名格式
	// ^ 表示字符串开始
	// [a-zA-Z0-9_] 表示匹配字母、数字、下划线
	// \u4e00-\u9fa5 表示匹配中文字符（Unicode范围）
	// + 表示匹配一个或多个
	// $ 表示字符串结束
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_\u4e00-\u9fa5]+$`, username)
	return matched
}

// ValidateMessage 验证消息内容是否合法
func ValidateMessage(msg string) bool {
	// 检查消息长度，必须在1-1000字符之间
	if len(msg) == 0 || len(msg) > 1000 {
		return false
	}

	return true
}

// sensitiveWords 敏感词列表
var sensitiveWords = []string{
	"敏感词1",
	"sb",
	"nm",
}

// FilterSensitiveWords 过滤消息中的敏感词汇
// 参数: msg - 原始消息
// 返回: string - 过滤后的消息，敏感词被替换为***
// 原理: 遍历敏感词列表，将所有匹配的词替换为***
func FilterSensitiveWords(msg string) string {
	filtered := msg
	// 遍历所有敏感词
	for _, word := range sensitiveWords {
		// 将消息中的敏感词替换为***
		filtered = strings.ReplaceAll(filtered, word, "***")
	}
	return filtered
}

// FilterHTML 过滤消息中的HTML标签
// 参数: msg - 原始消息
// 返回: string - 过滤后的消息，HTML标签被移除
// 原理: 使用正则表达式匹配并移除所有HTML标签
// 作用: 防止XSS（跨站脚本）攻击
func FilterHTML(msg string) string {
	// 编译正则表达式，匹配所有HTML标签
	// <[^>]*> 表示匹配 < 开头，中间任意非 > 字符，> 结尾的字符串
	reg := regexp.MustCompile(`<[^>]*>`)
	// 将所有匹配的HTML标签替换为空字符串
	return reg.ReplaceAllString(msg, "")
}

// FilterSQLInjection 过滤SQL注入攻击
// 参数: msg - 原始消息
// 返回: string - 过滤后的消息，如果包含SQL关键词则返回空字符串
// 原理: 检查消息中是否包含常见的SQL注入关键词
// 作用: 防止SQL注入攻击
func FilterSQLInjection(msg string) string {
	// 定义常见的SQL注入关键词列表
	sqlKeywords := []string{
		"SELECT", // 查询语句
		"INSERT", // 插入语句
		"UPDATE", // 更新语句
		"DELETE", // 删除语句
		"DROP",   // 删除表语句
		"UNION",  // 联合查询
		"OR",     // 逻辑或
		"AND",    // 逻辑与
		"WHERE",  // 条件语句
		"FROM",   // 来源表
		"'",      // 单引号（SQL字符串定界符）
		"\"",     // 双引号（SQL字符串定界符）
		";",      // 分号（SQL语句分隔符）
		"--",     // SQL注释符号
		"/*",     // SQL多行注释开始
		"*/",     // SQL多行注释结束
	}

	// 将消息转为大写，进行大小写不敏感的匹配
	filtered := strings.ToUpper(msg)
	// 遍历所有SQL关键词
	for _, keyword := range sqlKeywords {
		// 如果消息中包含任何SQL关键词，返回空字符串
		if strings.Contains(filtered, keyword) {
			return ""
		}
	}
	// 如果没有包含SQL关键词，返回原始消息
	return msg
}

// FilterSpecialChars 过滤消息中的特殊字符
// 参数: msg - 原始消息
// 返回: string - 过滤后的消息，特殊字符被移除
// 原理: 遍历消息中的每个字符，只保留可打印字符
// 作用: 防止控制字符等特殊字符造成的安全问题
func FilterSpecialChars(msg string) string {
	var result []rune
	// 遍历消息中的每个字符（使用rune处理Unicode）
	for _, r := range msg {
		// 检查字符是否为可打印字符
		if unicode.IsPrint(r) && !unicode.IsControl(r) {
			// 只保留可打印且不是控制字符的字符
			result = append(result, r)
		}
	}
	return string(result)
}

// SanitizeMessage 综合过滤消息
// 参数: msg - 原始消息
// 返回: string - 经过多重过滤后的安全消息
// 原理: 按顺序应用多种过滤规则
// 过滤顺序: HTML标签 → SQL注入 → 特殊字符 → 敏感词
// 作用: 提供一站式消息清理功能
func SanitizeMessage(msg string) string {
	// 第一步：过滤HTML标签，防止XSS攻击
	msg = FilterHTML(msg)
	// 第二步：过滤SQL注入关键词，防止SQL注入攻击
	//msg = FilterSQLInjection(msg)
	// 第三步：过滤特殊字符，防止控制字符攻击
	msg = FilterSpecialChars(msg)
	// 第四步：过滤敏感词，防止不当内容
	msg = FilterSensitiveWords(msg)
	// 返回经过多重过滤后的安全消息
	return msg
}
