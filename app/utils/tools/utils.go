package tools

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"log"
	"strconv"
	"strings"
	"unicode"

	"math/rand"
	"time"
)

func SHA1(s string) string {

	o := sha1.New()

	o.Write([]byte(s))

	return hex.EncodeToString(o.Sum(nil))

}

// Code 生成6位数随机码-- int
func Code() (res string) {
	rand.Seed(time.Now().Unix())
	rnd := rand.New(rand.NewSource(time.Now().Unix()))
	res = fmt.Sprintf("%06v", rnd.Intn(1000000))
	// 可能大家都已经发现了，如果随机生成的Code以0开头就会被阿里去掉，所以要稍微解决一下
	if res[0] == '0' {
		res = Code()
	}
	return
}
func GenerateRandomString(length int) string {
	charset := "0123456789" // 设置要使用的字符集合
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// 驼峰式写法转为下划线写法
func Camel2Case(name string) string {
	buffer := NewBuffer()
	for i, r := range name {
		if unicode.IsUpper(r) {
			if i != 0 {
				buffer.Append('_')
			}
			buffer.Append(unicode.ToLower(r))
		} else {
			buffer.Append(r)
		}
	}
	return buffer.String()
}

// 下划线写法转为驼峰写法
func Case2Camel(name string) string {
	name = strings.Replace(name, "_", " ", -1)
	name = strings.Title(name)
	return strings.Replace(name, " ", "", -1)
}

// 首字母大写
func Ucfirst(str string) string {
	for i, v := range str {
		return string(unicode.ToUpper(v)) + str[i+1:]
	}
	return ""
}

// 首字母小写
func Lcfirst(str string) string {
	for i, v := range str {
		return string(unicode.ToLower(v)) + str[i+1:]
	}
	return ""
}

// 内嵌bytes.Buffer，支持连写
type Buffer struct {
	*bytes.Buffer
}

func NewBuffer() *Buffer {
	return &Buffer{Buffer: new(bytes.Buffer)}
}

func (b *Buffer) Append(i interface{}) *Buffer {
	switch val := i.(type) {
	case int:
		b.append(strconv.Itoa(val))
	case int64:
		b.append(strconv.FormatInt(val, 10))
	case uint:
		b.append(strconv.FormatUint(uint64(val), 10))
	case uint64:
		b.append(strconv.FormatUint(val, 10))
	case string:
		b.append(val)
	case []byte:
		b.Write(val)
	case rune:
		b.WriteRune(val)
	}
	return b
}

func (b *Buffer) append(s string) *Buffer {
	defer func() {
		if err := recover(); err != nil {
			log.Println("*****内存不够了！******")
		}
	}()
	b.WriteString(s)
	return b
}

func CurrentTime() int64 {
	return time.Now().Local().Unix()
}

func CurrentDatestamp(day int) int64 {
	ts := time.Now().AddDate(0, 0, day)
	timeday := time.Date(ts.Year(), ts.Month(), ts.Day(), 0, 0, 0, 0, ts.Location())
	timeStampday := timeday.Unix()
	return timeStampday
}

func Time2Datestamp(stamp int64) int64 {
	//时间日期格式模板
	timeTemplate := "2006-01-02"
	//解析时间戳
	tm := time.Unix(stamp, 0)
	//格式化时间戳为日期时间字符串
	timeStr := tm.Format(timeTemplate)
	LOC, _ := time.LoadLocation("Asia/Shanghai")
	tim, _ := time.ParseInLocation(timeTemplate, timeStr, LOC)
	//获取该日期时间的时间戳
	chuo := tim.Unix()

	return chuo
}

func CurrentDate() string {

	return time.Now().Format("20060102")
}

func TimeStamp2DateTime(s int64) string {
	//返回time对象
	t := time.Unix(s, 0)
	return t.Format("2006/01/02 15:04:05")
}
