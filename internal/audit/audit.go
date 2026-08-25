package audit

import (
    "fmt"
    "log"
    "os"
    "sync"
)

type Logger struct {
    f  *os.File
    mu sync.Mutex
}

func Open(path string) (*Logger, error) {
    f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
    if err != nil {
        return nil, err
    }
    return &Logger{f: f}, nil
}

func (l *Logger) Printf(format string, args ...interface{}) {
    l.mu.Lock()
    defer l.mu.Unlock()
    if l.f != nil {
        fmt.Fprintf(l.f, format+"\n", args...)
    } else {
        log.Printf(format, args...)
    }
}

func (l *Logger) Close() error {
    l.mu.Lock()
    defer l.mu.Unlock()
    if l.f == nil {
        return nil
    }
    err := l.f.Close()
    l.f = nil
    return err
}
