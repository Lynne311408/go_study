package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
)

func IntoInt(str string) int {
	num, err := strconv.Atoi(str)
	if err != nil {
		fmt.Println("输入错误，请重新输入！", err)
	}
	return num
}

func Encodeing() {
	for {
		var str1 string
		fmt.Println("请选择编码类型")
		fmt.Println("Base64请输入：1，url请输入：2，hex请输入：3，返回编解码选择请输入：exit")
		_, err := fmt.Scanf("%s", &str1)
		if err != nil {
			fmt.Println("输入错误,请重新输入！", err)
			continue
		}
		if str1 == "exit" {
			fmt.Println("退出编码")
			break
		} else {
			num := IntoInt(str1)
			fmt.Println("请输入需要编码的内容：")
			var text string
			fmt.Scanln(&text)
			switch num {
			case 1:
				encoded := base64.StdEncoding.EncodeToString([]byte(text))
				fmt.Printf("Base64编码结果：%s\n", encoded)
				continue
			case 2:
				encoded := url.QueryEscape(text)
				fmt.Printf("Url编码结果：%s\n", encoded)
				continue
			case 3:
				encoded := hex.EncodeToString([]byte(text))
				fmt.Printf("Hex编码结果：%s\n", encoded)
				continue
			default:
				fmt.Println("输入错误，请重新输入！")
				continue
			}
		}
	}
	return
}

func Decoding() {
	for {
		var str2 string
		fmt.Println("请选择解码类型")
		fmt.Println("Base64请输入：1，url请输入：2，hex请输入：3，返回编解码选择请输入：exit")
		_, err := fmt.Scanf("%s", &str2)
		if err != nil {
			fmt.Println("输入错误,请重新输入！", err)
			continue
		}
		if str2 == "exit" {
			fmt.Println("退出解码")
			break
		} else {
			num := IntoInt(str2)
			switch num {
			case 1:
				fmt.Println("请输入需要解码的内容：")
				var encoded string
				fmt.Scanln(&encoded)
				decoded, err := base64.StdEncoding.DecodeString(encoded)
				if err != nil {
					fmt.Println("解码失败!", err)
					continue
				}
				fmt.Println("Base64解码结果:", string(decoded))
				continue
			case 2:
				fmt.Println("请输入需要解码的内容：")
				var encoded string
				fmt.Scanln(&encoded)
				decoded, err := url.QueryUnescape(encoded)
				if err != nil {
					fmt.Println("解码失败！", err)
					continue
				}
				fmt.Println("Url解码结果:", decoded)
				continue
			case 3:
				fmt.Println("请输入需要解码的内容：输入合法的十六进制字符串（只包含a—f，A—F，0—9，且长度为偶数）")
				var encoded string
				fmt.Scanln(&encoded)
				decoded, err := hex.DecodeString(encoded)
				if err != nil {
					fmt.Println("解码失败!请输入合法的十六进制字符串！", err)
					continue
				}
				fmt.Printf("Hex解码结果：%s\n", decoded)
				continue
			default:
				fmt.Println("输入错误，请重新输入！")
			}
		}
	}
	return
}

func main() {
	var str string
	for {
		fmt.Println("编码请输入：1，解码请输入：2，退出程序请输入：exit")
		_, err := fmt.Scanf("%s", &str)
		if err != nil {
			fmt.Println("输入错误,请重新输入！", err)
			continue
		}

		if str == "exit" {
			fmt.Println("退出程序")
			break
		} else {
			num := IntoInt(str)
			switch num {
			case 1:
				Encodeing()
			case 2:
				Decoding()
			default:
				fmt.Println("输入错误，请重新输入！")
				continue
			}

		}
	}

}
