package main

import _ "embed"

//go:embed resources/icon.png
var appIconPNG []byte

// makeTrayIconPNG 返回嵌入的应用图标 PNG，保证 .exe、窗口标题栏与系统托盘图标一致。
func makeTrayIconPNG() []byte {
	return appIconPNG
}
