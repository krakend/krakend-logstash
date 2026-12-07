package logstash

import (
	"io"
	"testing"

	gologging "github.com/krakend/krakend-gologging/v3"
	"github.com/luraproject/lura/v3/config"
)

func BenchmarkLogger(b *testing.B) {
	cfg := config.ExtraConfig{
		gologging.Namespace: map[string]interface{}{"level": LEVEL_ERROR},
		Namespace:           nil,
	}
	logger, err := NewLogger(cfg, io.Discard)
	if err != nil {
		b.Fatal(err)
	}

	b.Run("dropped", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			logger.Info("[ENDPOINT: GET /foo]", "Building the proxy pipe", "for the backend")
		}
	})
	b.Run("written", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			logger.Error("[ENDPOINT: GET /foo]", "Building the proxy pipe", "for the backend")
		}
	})
}
