package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var toMorse = map[rune]string{
	'A': ".-", 'B': "-...", 'C': "-.-.", 'D': "-..", 'E': ".", 'F': "..-.",
	'G': "--.", 'H': "....", 'I': "..", 'J': ".---", 'K': "-.-", 'L': ".-..",
	'M': "--", 'N': "-.", 'O': "---", 'P': ".--.", 'Q': "--.-", 'R': ".-.",
	'S': "...", 'T': "-", 'U': "..-", 'V': "...-", 'W': ".--", 'X': "-..-",
	'Y': "-.--", 'Z': "--..",
	'0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-",
	'5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.",
	'.': ".-.-.-", ',': "--..--", '?': "..--..", '\'': ".----.", '!': "-.-.--",
	'/': "-..-.", '(': "-.--.", ')': "-.--.-", '&': ".-...", ':': "---...",
	';': "-.-.-.", '=': "-...-", '+': ".-.-.", '-': "-....-", '_': "..--.-",
	'"': ".-..-.", '$': "...-..-", '@': ".--.-.",
}

var fromMorse map[string]rune

func init() {
	fromMorse = make(map[string]rune, len(toMorse))
	for k, v := range toMorse {
		fromMorse[v] = k
	}
}

// 把文本编码成摩斯电码，词之间用 " / " 隔开，字符之间用空格。
func encode(s string) string {
	words := strings.FieldsFunc(strings.ToUpper(s), func(r rune) bool {
		return r == ' ' || r == '\n' || r == '\t'
	})
	var out []string
	for _, w := range words {
		var chars []string
		for _, r := range w {
			if m, ok := toMorse[r]; ok {
				chars = append(chars, m)
			}
		}
		out = append(out, strings.Join(chars, " "))
	}
	return strings.Join(out, " / ")
}

// 解码摩斯电码，输入里字符用空格隔开、词用 " / " 或 "/" 隔开。
func decode(s string) string {
	s = strings.ReplaceAll(s, " / ", "/")
	words := strings.Split(s, "/")
	var out []string
	for _, w := range words {
		w = strings.TrimSpace(w)
		var chars []string
		for _, code := range strings.Fields(w) {
			if r, ok := fromMorse[code]; ok {
				chars = append(chars, string(r))
			} else {
				chars = append(chars, "?")
			}
		}
		out = append(out, strings.Join(chars, ""))
	}
	return strings.Join(out, " ")
}

func main() {
	mode := "encode"
	args := os.Args[1:]
	var texts []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-d", "--decode":
			mode = "decode"
		case "-e", "--encode":
			mode = "encode"
		case "-h", "--help":
			fmt.Println("go-morse 摩斯电码编解码")
			fmt.Println("用法: go-morse [-e|-d] <文本>")
			fmt.Println("  -e  编码（默认）")
			fmt.Println("  -d  解码")
			return
		default:
			texts = append(texts, args[i])
		}
	}

	if len(texts) == 0 {
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			texts = []string{scanner.Text()}
		}
	}

	for _, t := range texts {
		if mode == "decode" {
			fmt.Println(decode(t))
		} else {
			fmt.Println(encode(t))
		}
	}
}
