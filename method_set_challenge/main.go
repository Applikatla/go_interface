package main

import "fmt"

type Logger interface {
	Log(string)
}

type FileLogger struct{}

func (f *FileLogger) Log(msg string) {
	fmt.Println(msg)
}

type Writer interface {
	Write()
}

type Data struct{}

func (d Data) Write() {}

func main() {
	var l Logger
	file := FileLogger{}
	l = &file
	l.Log("hello")
	var w Writer
	d := Data{}
	w = &d
	_ = w
}
