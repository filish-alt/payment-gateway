package src

import (
	"github.com/cucumber/godog/colors"
	"io"
	"log"
	"os"
)

var (
	info    = log.New(os.Stdout, "info: ", log.Ldate|log.Ltime|log.Lshortfile)
	warn    = log.New(os.Stdout, "warn: ", log.Ldate|log.Ltime|log.Lshortfile)
	err     = log.New(os.Stderr, "err: ", log.Ldate|log.Ltime|log.Lshortfile)
	printer = log.New(os.Stdout, "", 0)
)

type Logger struct {
	prefix string
}

func (l *Logger) SetOutput(w io.Writer) {
	info.SetOutput(w)
	warn.SetOutput(w)
	err.SetOutput(w)
	printer.SetOutput(w)
}
func NewLogger(prefix string) *Logger {
	return &Logger{prefix}
}
func (l *Logger) SetPrefix(prefix string) {
	l.prefix = prefix
}
func (l *Logger) GetPrefix() string {
	return l.prefix
}
func (l *Logger) Info(args ...interface{}) {
	l.Infof("%v", args)
}

func (l *Logger) Infoln(args ...interface{}) {
	l.Infof("\n%v", args)
}

func (l *Logger) Infof(format string, args ...interface{}) {
	info.Printf("[ %s ] "+format, append([]interface{}{l.prefix}, args...)...)
}

func (l *Logger) Warn(args ...interface{}) {
	l.Warnf("%v", args)
}

func (l *Logger) Warnln(args ...interface{}) {
	l.Warnf("\n%v", args)
}

func (l *Logger) Warnf(format string, args ...interface{}) {
	warn.Printf(colors.Yellow("[ %s ] "+format), append([]interface{}{l.prefix}, args...)...)
}

func (l *Logger) Error(args ...interface{}) {
	l.Errorf("%v", args)
}

func (l *Logger) Errorln(args ...interface{}) {
	l.Errorf("\n%v", args)
}

func (l *Logger) Errorf(format string, args ...interface{}) {
	err.Printf(colors.Red("[ %s ] "+format), append([]interface{}{l.prefix}, args...)...)
}

func (l *Logger) Success(args ...interface{}) {
	l.Successf("%v", args)
}

func (l *Logger) Successln(args ...interface{}) {
	l.Successf("\n%v", args)
}

func (l *Logger) Successf(format string, args ...interface{}) {
	printer.Printf(colors.Green("[ %s ] "+format), append([]interface{}{l.prefix}, args...)...)
}
