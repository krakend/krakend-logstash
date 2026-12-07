// Package logstash provides a logstash formatter for the krakend-gologging pkg
package logstash

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	gologging "github.com/krakend/krakend-gologging/v3"
	"github.com/luraproject/lura/v3/config"
	"github.com/luraproject/lura/v3/logging"
	"github.com/luraproject/lura/v3/proxy"
	oplogging "github.com/op/go-logging"
)

const Namespace = "telemetry/logstash"

var (
	ErrNothingToLog = errors.New("nothing to log")
	ErrWrongConfig  = fmt.Errorf("getting the extra config for the krakend-logstash module")
	hostname        = "localhost"
	loggingPattern  = "%{message}"
)

func init() {
	name, err := os.Hostname()
	if err == nil {
		hostname = name
	}
}

// NewLogger returns a krakend logger wrapping a gologging logger
func NewLogger(cfg config.ExtraConfig, ws ...io.Writer) (logging.Logger, error) {
	_, ok := cfg[Namespace]
	if !ok {
		return nil, ErrWrongConfig
	}
	serviceName := "KRAKEND"
	gologging.DefaultPattern = loggingPattern

	// creating a copy of the config to avoid changing the original one
	c, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}

	var cfgCopy config.ExtraConfig
	if err := json.Unmarshal(c, &cfgCopy); err != nil {
		return nil, err
	}

	if tmp, ok := cfgCopy[gologging.Namespace]; ok {
		if section, ok := tmp.(map[string]interface{}); ok {
			if tmp, ok = section["prefix"]; ok {
				if v, ok := tmp.(string); ok {
					serviceName = v
				}
				delete(section, "prefix")
			}
		}
	}

	loggr, err := gologging.NewLogger(cfgCopy, ws...)
	if err != nil {
		return nil, err
	}

	gCfg, _ := gologging.ConfigGetter(cfgCopy).(gologging.Config)
	// gologging.NewLogger has already rejected a missing config or an invalid level
	level, _ := oplogging.LogLevel(gCfg.Level)

	return &Logger{logger: loggr, serviceName: serviceName, level: level, checkLevel: true}, nil
}

// Logger is a wrapper over a github.com/luraproject/lura/logging logger
type Logger struct {
	logger      logging.Logger
	serviceName string
	// level is the most verbose level written, checked before formatting a line
	// when checkLevel is set. A Logger built without NewLogger formats every line
	// and leaves the level check to the wrapped logger.
	level      oplogging.Level
	checkLevel bool
}

// enabled tells whether a line of the given level is written
func (l *Logger) enabled(level oplogging.Level) bool {
	return !l.checkLevel || level <= l.level
}

var now = time.Now

func (l *Logger) format(logLevel LogLevel, v ...interface{}) ([]byte, error) {
	if len(v) == 0 {
		return []byte{}, ErrNothingToLog
	}

	msg, ok := v[0].(string)
	if !ok {
		msg = fmt.Sprintf("%+v", v[0])
	}
	record := map[string]interface{}{}
	if len(v) > 1 {
		for _, ctx := range v[1:] {
			switch value := ctx.(type) {
			case map[string]interface{}:
				for k, item := range value {
					record[k] = item
				}
			case int:
				msg = fmt.Sprintf("%s %d", msg, value)
			case bool:
				msg = fmt.Sprintf("%s %t", msg, value)
			case float64:
				msg = fmt.Sprintf("%s %f", msg, value)
			case string:
				msg += " " + value
			case *proxy.Request:
				record["proxy.Request"] = value
			case *proxy.Response:
				record["proxy.Response"] = value
			default:
				record[fmt.Sprintf("%T", ctx)] = ctx
			}
		}
	}

	record["@version"] = 1
	record["@timestamp"] = now().Format(ISO_8601)
	record["module"] = l.serviceName
	record["host"] = hostname
	record["message"] = msg
	record["level"] = logLevel

	return json.Marshal(record)
}

// Debug implements the logger interface
func (l *Logger) Debug(v ...interface{}) {
	if !l.enabled(oplogging.DEBUG) {
		return
	}
	data, err := l.format(LEVEL_DEBUG, v...)
	if err != nil {
		return
	}
	l.logger.Debug(string(data))
}

// Info implements the logger interface
func (l *Logger) Info(v ...interface{}) {
	if !l.enabled(oplogging.INFO) {
		return
	}
	data, err := l.format(LEVEL_INFO, v...)
	if err != nil {
		return
	}
	l.logger.Info(string(data))
}

// Warning implements the logger interface
func (l *Logger) Warning(v ...interface{}) {
	if !l.enabled(oplogging.WARNING) {
		return
	}
	data, err := l.format(LEVEL_WARNING, v...)
	if err != nil {
		return
	}
	l.logger.Warning(string(data))
}

// Error implements the logger interface
func (l *Logger) Error(v ...interface{}) {
	if !l.enabled(oplogging.ERROR) {
		return
	}
	data, err := l.format(LEVEL_ERROR, v...)
	if err != nil {
		return
	}
	l.logger.Error(string(data))
}

// Critical implements the logger interface
func (l *Logger) Critical(v ...interface{}) {
	if !l.enabled(oplogging.CRITICAL) {
		return
	}
	data, err := l.format(LEVEL_CRITICAL, v...)
	if err != nil {
		return
	}
	l.logger.Critical(string(data))
}

// Fatal implements the logger interface
func (l *Logger) Fatal(v ...interface{}) {
	data, err := l.format(LEVEL_CRITICAL, v...)
	if err != nil {
		return
	}
	l.logger.Fatal(string(data))
}

type LogLevel string

const (
	LEVEL_DEBUG    = "DEBUG"
	LEVEL_INFO     = "INFO"
	LEVEL_WARNING  = "WARNING"
	LEVEL_ERROR    = "ERROR"
	LEVEL_CRITICAL = "CRITICAL"

	ISO_8601 = "2006-01-02T15:04:05.000000-07:00"
)
